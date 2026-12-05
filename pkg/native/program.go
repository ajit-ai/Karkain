package native

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"

	"karkain/pkg/parser"
)

// Straight-line program lowering, Phase 145.
//
// Supported surface (gate-pinned, everything else is a deterministic
// K145 error): top-level `func` declarations (Γëñ6 params; int params and
// int returns only), `let` bindings of ints and strings, int/string
// literals, `+ - *` on ints, unary minus, calls, `print(expr)` of an int
// or string, and `return` (main's value becomes the process exit code;
// a missing trailing return yields 0). Slot kinds are tracked so a
// string never flows into int code: that is a K145 error, never a
// miscompile. Types are otherwise trusted from the source ΓÇö callers
// validate first; the gate fixtures are fixed programs.
//
// Values live in stack slots ([rsp+off], 8 bytes each): params, then one
// slot per let (two for strings: ptr+len), then the binary-operand scratch
// stack, then the caller-frame extras area, then a fixed 96-byte argument
// spill area (6 args x 16 bytes). Eval scratch is rax/rcx/rdx (+ the
// stack) ONLY, so argument spill slots and not-yet-loaded argument
// registers are never disturbed by nested evaluation. Helpers take fixed
// registers and may clobber anything.
//
// Native calling convention (Phase 148): argument 8-byte units pack in
// order ΓÇö ints take one unit, strings two (ptr+len). Units 0-5 travel in
// RDI,RSI,RDX,RCX,R8,R9; further units travel in the caller-frame extras
// array whose address reaches the callee in R10 (set with lea just before
// the call; the callee homes stack units at entry, before R10 can die).
// String returns leave (RAX=ptr, RDX=len). rsp never moves during argument
// evaluation: register units stage through the per-arg spill, extras
// through the extras area, and only then do registers reload.

// OS names accepted by CompileProgramForOS (Phase 149). Emission is
// pure Go on every host; only the container, the syscall numbers (or
// kernel32 boundary on Windows) and the _start tail vary per OS.
const (
	OSLinux   = "linux"
	OSWindows = "windows"
	OSMacOS   = "macos"
)

// Win32 standard-handle pseudo-handles, in the form GetStdHandle takes them
// (the two negative values). Phase 152-B0: the Windows write path resolved
// GetStdHandle(STD_OUTPUT_HANDLE) unconditionally, so a diagnostic aimed at
// stderr could not be emitted on PE at all. emitWriteStderr now selects the
// stream explicitly; emitWrite's stdout sequence is untouched.
const (
	stdOutHandle uint32 = 0xFFFFFFF5
	stdErrHandle uint32 = 0xFFFFFFF6
)

// sysWrite returns the write syscall number for the target OS
// (Linux/macOS raw-syscall path; Windows uses kernel32 instead).
func (b *Builder) sysWrite() uint32 {
	if b.goos == OSMacOS {
		return 0x2000004
	}
	return 1
}

// sysExit returns the exit syscall number for the target OS.
func (b *Builder) sysExit() uint32 {
	if b.goos == OSMacOS {
		return 0x2000001
	}
	return 60
}

// argRegs is the user-function calling convention (System V order).
var argRegs = []Reg{RDI, RSI, RDX, RCX, R8, R9}

// argSpillBytes reserves caller-side spill space for 6 args x (ptr+len).
const argSpillBytes = 96

// maxBinDepth bounds nested binary-expression evaluation. Binary operands
// stage through depth-indexed scratch slots (never push: pushing moves rsp
// and silently shifts every frame-relative slot address ΓÇö the Phase-147
// `add(20,22) = 40` defect, where the right operand re-read slot a).
// Nesting deeper than this is a loud K145 error, never a silent miscompile.
const maxBinDepth = 64

// addrPatch records an imm64 placeholder resolving to a .rodata address.
type addrPatch struct {
	pos   int
	roOff uint64
}

// iatPatch records a movabs placeholder resolving to a PE IAT slot
// address (Phase 149): kernel32 calls go through the import table.
type iatPatch struct {
	pos   int
	index int
}

// absPatch records a mov-[imm64] placeholder resolving to a PE IAT slot
// address (Phase 149): the loader-independent bootstrap publishes the
// PEB-resolved kernel32 addresses straight into the slots.
type absPatch struct {
	pos   int
	index int
}

// Value kinds (Phase 150A): the native Value model. KindInt is zero so
// every pre-150 default (untyped parameters, missing returns, unknown
// slots) keeps meaning int without touching its logic. Strings and arrays
// occupy two frame slots (ptr+len); ints and floats occupy one slot
// (floats carry f64 bits, converted to XMM only inside arithmetic).
const (
	KindInt = iota
	KindString
	KindFloat
	KindArray
	// KindStruct is a pointer to a field area (Phase 150B3b). It occupies
	// ONE 8-byte unit, exactly like an int: the value IS the address of the
	// record. That is what makes field assignment (`p.x = 1`) and passing a
	// record to a function work without copying any bytes.
	KindStruct
	// KindMap is a pointer to a map header in the heap arena (Phase 150B3c).
	// One 8-byte unit, like a record: the value IS the address of the header,
	// so passing a map to a function copies no bytes and both sides see the
	// same entries.
	KindMap
	// KindStringArray is a string array: a (base, count) header in the frame,
	// whose elements are 16-byte (ptr, len) pairs in the heap arena. Used for
	// the result of split().
	KindStringArray
)

// kindUnits returns the 8-byte frame/call slots a value kind occupies.
func kindUnits(k int) int {
	if k == KindString || k == KindArray || k == KindStringArray {
		return 2
	}
	return 1
}

// kindName renders a kind for K145 diagnostics.
func kindName(k int) string {
	switch k {
	case KindString:
		return "string"
	case KindFloat:
		return "float"
	case KindArray:
		return "array"
	case KindStringArray:
		return "string array"
	case KindStruct:
		return "struct"
	case KindMap:
		return "map"
	default:
		return "int"
	}
}

// Map layout (Phase 150B3c). A map value is the ADDRESS of a header allocated
// in the heap arena, with the entries stored inline after the header, so a map
// is one self-contained arena region with nothing to keep in sync.
//
//	header: [count][capacity]
//	entry:  [key][value0][value1][pad]
//
// Entries are scanned LINEARLY, matching the C runtime's map_get/map_set
// (which walk parallel key/value arrays). Matching the oracle is deliberate:
// a hash table here would give the two engines different iteration order for
// no v1 benefit. The stride is 32 bytes (4 units) so an index scales with a
// shift rather than a multiply.
//
// v1 key and value kinds are static in the source, so no runtime tag is
// needed: an int value occupies value0 with value1 zero, a string value is
// (value0=ptr, value1=len), and the reader knows which from the expression it
// is lowering. Keys are ints in v1.
const (
	mapHeaderUnits = 2
	mapEntryUnits  = 4
	mapEntryBytes  = mapEntryUnits * 8
	// mapEntryShift turns an entry index into a byte offset for the 32-byte
	// entry stride (32 = 1 << 5), so the scan never multiplies.
	mapEntryShift  = 5
	mapHeaderBytes = mapHeaderUnits * 8
	// Header field offsets, in bytes from the map address.
	mapCountOff = 0
	mapCapOff   = 8
	// Entry field offsets, in bytes from the entry address.
	mapKeyOff  = 0
	mapVal0Off = 8
	mapVal1Off = 16
)

// structInfo is the compile-time layout of one `type X struct {...}`
// declaration (Phase 150B3b).
//
// Because the layout is fixed when the field area is reserved in the frame,
// reading or writing a field is a single load or store at a constant
// displacement from the record address -- there is no descriptor lookup and no
// per-field tag at runtime. Field order is declaration order; every field
// starts on an 8-byte boundary, which is the only granularity the 150B value
// model uses, so no padding rules are needed.
type structInfo struct {
	name    string
	fields  []parser.StructField
	offs    []int // byte offset of each field within the record
	kinds   []int // value kind of each field
	size    int   // total bytes of the field area
	fieldIx map[string]int
}

// structField resolves a field name to its byte offset and value kind.
func (s *structInfo) structField(name string) (off, kind int, ok bool) {
	ix, ok := s.fieldIx[name]
	if !ok {
		return 0, 0, false
	}
	return s.offs[ix], s.kinds[ix], true
}

// newStructInfo lays a declaration out in declaration order. A string field
// occupies two units (ptr+len) exactly as a standalone string value does; an
// int or float field occupies one.
func newStructInfo(name string, fields []parser.StructField) (*structInfo, error) {
	si := &structInfo{name: name, fields: fields, fieldIx: map[string]int{}}
	for _, f := range fields {
		if _, dup := si.fieldIx[f.Name]; dup {
			return nil, fmt.Errorf("error[K145]: duplicate field '%s' in struct '%s'", f.Name, name)
		}
		k := KindInt
		switch f.Type {
		case "int", "":
			// An int field. The parser records the explicit `int`
			// annotation and omits the type for a bare `x` field.
			k = KindInt
		case "string":
			k = KindString
		case "float":
			k = KindFloat
		default:
			// Anything that is not a known scalar is a loud refusal rather
			// than a silently mis-sized record: nested records, arrays and
			// maps inside a struct are not part of 150B3b.
			return nil, fmt.Errorf("error[K145]: unsupported field type '%s' for field '%s' in struct '%s' (int, string and float fields only)", f.Type, f.Name, name)
		}
		si.fieldIx[f.Name] = len(si.offs)
		si.offs = append(si.offs, si.size)
		si.kinds = append(si.kinds, k)
		si.size += 8 * kindUnits(k)
	}
	return si, nil
}

// Builder lowers one program to .text+.rodata.
type Builder struct {
	e        *Emitter
	goos     string // Phase 149: OSLinux, OSWindows or OSMacOS
	rodata   []byte
	strs     map[string]uint64
	patches  []addrPatch
	ipatches []iatPatch // Phase 149: PE import-slot placeholders
	apatches []absPatch // Phase 149: bootstrap IAT publishes
	funcs    map[string]bool
	ftab     map[string]*parser.FuncDecl // Phase 148: name -> declaration (arity, param kinds)
	retKind  map[string]int              // Phase 150A: name -> value kind (was bool string-ness)
	slots    map[string]int
	kinds    map[string]int // Phase 150A: name -> value kind (was bool string-ness)
	frame    int
	binTemp  int // Phase 147: base offset of the binary-operand scratch stack
	// Phase 150B: base offset of the string-concat staging area. Separate
	// from binTemp because a concat needs five units per nesting level
	// (left ptr/len, right ptr/len, block) where an int binary needs one.
	strTemp    int
	extrasBase int // Phase 148: base offset of the caller-frame extras area
	scanErr    error
	uid        int // Phase 148: monotonically increasing label discriminator
	loops      []loopTgt
	// Phase 150A: per-statement hidden for-in index slots, keyed by the
	// ForInStmt node itself. A single shared "for$idx" slot would make a
	// nested for-in resume its parent with the inner loop's counter, so
	// each loop owns its own 8 bytes. Keying by node keeps the layout
	// pass (scanLets) and the emission pass (emitForIn) in agreement
	// without depending on traversal order or source line numbers.
	forIdx map[*parser.ForInStmt]int
	// Phase 150A: whether the program can reach a float value at all.
	// Decided by a whole-unit pre-pass (scanFloatUsage) because
	// emitHelpers runs before any function body is emitted, so a flag
	// set during emission would be too late. Gating print_float on it
	// keeps every int/string-only image byte-identical to increment 149
	// instead of carrying ~700 bytes of unused formatter.
	usesFloat bool
	// Phase 150B: whether the program concatenates strings anywhere, and the
	// arena size that provably suffices. Both come from one pre-pass
	// (scanValueUsage) so the allocator, the frame layout and the emission
	// all agree without re-deriving anything.
	usesConcat bool
	// usesStrEq: the program compares two strings for equality, which also
	// needs the string scratch area. Kept apart from usesConcat because only
	// concatenation needs the heap ΓÇö comparison reads bytes in place.
	usesStrEq bool
	// usesStrSlice: the program slices a string, which also needs the string
	// staging area (and, like comparison, no heap).
	usesStrSlice bool
	// usesStrField: the program assigns a string FIELD of a record. The
	// value must be staged in the frame between the two stores, so it needs
	// the same staging area -- and, like the other string operations, no
	// heap. Phase 150B3b.
	usesStrField bool
	// usesPush: the program calls push(), which needs the heap arena (and,
	// unlike the string operations, the string staging area for its copy).
	usesPush bool
	// pushInLoop: a push() reached from inside a loop body. Its runtime count
	// is not bounded at compile time, so the arena bound cannot cover it and
	// it is refused with a loud K145 instead.
	pushInLoop bool
	// concatInLoop: a string `+` reached from inside a loop body. Phase 152-A.
	// The concat arena bound is `sites * totalLiteralBytes`, whose proof
	// requires each site to run at most once; inside a loop the same site runs
	// once per iteration, so the bound does not hold and the arena would be
	// exhausted mid-loop, trapping at an arbitrary iteration. Refused by name,
	// on exactly the same rule as pushInLoop.
	concatInLoop bool
	concatInLoopFuncs map[string]bool // per-function: which functions have a concat in a loop body
	// usesRuntimeError: the program contains an operation that can raise a
	// Phase-100 runtime error. Phase 152-B0: gates the reporter helper, so a
	// program that cannot fail keeps its exact increment-149 bytes. The test
	// is deliberately an over-approximation (ANY index expression), because
	// the pre-pass runs before type inference and an unused reporter costs
	// bytes while a missing one costs a link failure.
	usesRuntimeError bool
	// sourceFile: the .kark path this image was compiled from, used only to
	// build the `file:line` part of a runtime-error diagnostic. Phase
	// 152-B0: the native target previously had no notion of a source file at
	// all, which is why the C23 basename semantics had to be mirrored here
	// (filepath.Base) so the two engines' diagnostics compare identically.
	sourceFile string
	// Phase 152-B1: the native string-codec builtins. One flag per builtin so
	// each helper is emitted only when the program actually calls it, which
	// keeps every other image byte-identical. See scanStringCodecs.
	usesTrim         bool
	usesHexDecode    bool
	usesBase64Encode bool
	usesBase64Decode bool
	usesSHA256       bool
	stringCodecSites int
	stringCodecMaxIn int
	// codecArenaBytes is the heap contribution the codec helpers need, computed
	// in CompileProgramForOSSource from stringCodecSites and stringCodecMaxIn.
	codecArenaBytes int
	// codecTemp is the frame offset of the five-unit staging area used by a
	// string-codec call site (arg ptr, arg len, file ptr, file len, line).
	codecTemp int
	// Phase 150B: the bump arena. Layout is a 16-byte header followed by
	// heapSize usable bytes: [cursor][limit][data...]. cursor and limit
	// are ABSOLUTE addresses held in the arena itself, so the allocator
	// needs no globals and no writable image text; they are initialised
	// lazily on the first alloc (a zero cursor means "not yet started").
	// `heap` is nil for any program that never allocates, which is what
	// keeps every pre-150B image byte-identical.
	heap     []byte
	heapSize int
	// hpatches resolve to absolute addresses inside the arena, exactly as
	// patches do for .rodata. PE needs them in the DIR64 fixup list (the
	// host loader rebases), so buildReloc joins this list.
	hpatches []addrPatch
	// Phase 150B3b: struct declarations by name, with their compile-time
	// field layout. Collected before any function is laid out, because a
	// parameter annotation (`p Point`) and a literal (`Point { x: 1 }`) both
	// have to resolve to a layout before the frame is sized.
	structs map[string]*structInfo
	// structParam records, per function, which parameters are records and of
	// which declared type. Karkain has no receiver syntax, so the record
	// idiom is a free function taking the record as an argument; the
	// annotation names the type. Without an annotation a record parameter is
	// a loud K145 rather than an inferred guess.
	structParam map[string]string
	// retStruct names the struct type a function returns ("" when it returns
	// no record). A record return is a single unit -- the address -- so it
	// travels in RAX exactly like an int.
	retStruct map[string]string
	// structNames maps a variable name to the struct type it holds, so a
	// field access knows which layout to read. Filled by the layout pass.
	structNames map[string]string
	// fname is the function currently being laid out or emitted. The layout
	// pass needs it to resolve a record parameter's type ("func.param"), and
	// several diagnostics name it.
	fname string
	// retRec holds, per ReturnStmt, the frame offset of the field area
	// reserved for a returned record literal. A returned record has no name
	// to key a slot by, so the area is reserved by the layout pass and
	// looked up here by node -- the same keying rule the for-in index uses,
	// so nested returns cannot collide.
	retRec map[*parser.ReturnStmt]int
	// recArgArea holds, per StructLiteral, the frame offset of the field area
	// reserved for a record literal that appears DIRECTLY as a call argument
	// (`f(P { x: 1 })`). Such a literal has no `let` to own its area, but
	// the callee receives only the address, so the record must live
	// somewhere until the call -- and the only correct place is this
	// function's frame, reserved by the layout pass (the arena cannot be
	// used because its bound counts only string concatenations).
	// Keyed by the literal node so a call with several record arguments gets
	// a distinct area for each.
	recArgArea map[*parser.StructLiteral]int
	// Phase 150B3c: whether the program uses a map anywhere (gates the map
	// helpers) and how large the arena must be to hold every map it creates.
	// Both come from scanMapUsage.
	usesMap bool
	// mapInLoop: a map INSERTION reached from inside a loop body. The number
	// of insertions is then unbounded at compile time, so no capacity bound
	// can cover it and it is refused with a loud K145 -- the same honest
	// bound push() uses.
	mapInLoop bool
	// mapCap is the capacity written into every map header: the largest
	// entry count any single map can reach (its literal entries plus every
	// insert site that could target it). Sizing every map to the global
	// maximum is deliberately generous -- it costs arena bytes but removes
	// any need to prove which map an insert targets.
	mapCap int
	// Phase 150C: mapStage is a single 8-byte frame unit, reserved only when
	// the program uses a map, used to carry the KEY across the evaluation of
	// the value. A key and a value are two independent expressions, and
	// emitExpr leaves both in RAX, so without a slot the value's evaluation
	// overwrote the key and map_set was handed a garbage key: reads always
	// missed, and a two-entry literal stored both pairs under the same key
	// (so len() reported 1). Reserved per function next to the other
	// conditional areas, so a program without a map keeps its exact frame
	// and therefore its exact bytes.
	mapStage int
	// prog is the program being lowered, retained so the value-kind lookup
	// for a map (which must inspect the literal's entries) can walk it
	// without threading the AST through every classifier signature.
	prog *parser.Program
	// Phase 150C: register allocation state, per function. regOf maps a
	// local name to the callee-saved register holding it; a name absent
	// from the map lives in its frame slot exactly as it did pre-150C,
	// which is what makes spilling the proven path rather than a new
	// one. regsUsed is the push/pop list in allocRegs order, and it is
	// empty whenever allocation did not engage, so a function that does
	// not qualify keeps its exact pre-150C prologue.
	regOf    map[string]Reg
	regsUsed []Reg
}

// mapValueKind returns the kind of the values in map `name` (Phase 150B3c).
//
// The value kind is not stored in the map: entries are untyped at runtime (the
// same entry could be read as either unit pair), and the reader already knows
// from the source what it expects. So the kind is recovered from the map's
// literal entries and must AGREE across them. A map whose entries disagree is
// a loud K145 rather than a silent pick-one, because the two reads would
// return different types for the same map.
func (b *Builder) mapValueKind(name string) (int, error) {
	kind, seen, err := KindInt, false, error(nil)
	if b.prog == nil {
		return KindInt, fmt.Errorf("error[K145]: cannot determine the value kind of map '%s'", name)
	}
	var visit func(n parser.Node, inMap bool)
	visit = func(n parser.Node, inMap bool) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *parser.VarDeclStmt:
			if x.Name == name {
				if ml, ok := x.Value.(*parser.MapLiteral); ok {
					for _, v := range ml.Values {
						k := KindInt
						if b.isStringNode(v) {
							k = KindString
						}
						if !seen {
							kind, seen = k, true
						} else if kind != k {
							err = fmt.Errorf("error[K145]: map '%s' mixes %s and %s values", name, kindName(kind), kindName(k))
						}
					}
				}
			}
			// A nested map literal (or an expression containing one) must be
			// walked too, or a map defined only in an inner scope is never
			// seen at all.
			visit(x.Value, false)
		case *parser.MapLiteral:
			for _, v := range x.Values {
				visit(v, false)
			}
		case *parser.FuncDecl:
			for _, s := range x.Body {
				visit(s, false)
			}
		case *parser.PrintStmt:
			visit(x.Value, false)
		case *parser.ExprStmt:
			if be, ok := x.Expression.(*parser.BinaryExpr); ok && be.Operator == "=" {
				if ix, ok := be.Left.(*parser.IndexExpr); ok {
					if id, ok := ix.Left.(*parser.Identifier); ok && id.Name == name {
						k := KindInt
						if b.isStringNode(be.Right) {
							k = KindString
						}
						if !seen {
							kind, seen = k, true
						} else if kind != k {
							err = fmt.Errorf("error[K145]: map '%s' mixes %s and %s values", name, kindName(kind), kindName(k))
						}
					}
				}
			}
			visit(x.Expression, false)
		case *parser.ReturnStmt:
			visit(x.Value, false)
		case *parser.IfStmt:
			visit(x.Condition, false)
			for _, s := range x.Consequence {
				visit(s, false)
			}
			for _, s := range x.Alternative {
				visit(s, false)
			}
		case *parser.WhileStmt:
			visit(x.Condition, false)
			for _, s := range x.Body {
				visit(s, false)
			}
		case *parser.ForStmt:
			visit(x.Condition, false)
			visit(x.Init, false)
			visit(x.Post, false)
			for _, s := range x.Body {
				visit(s, false)
			}
		case *parser.ForInStmt:
			visit(x.Iter, false)
			for _, s := range x.Body {
				visit(s, false)
			}
		case *parser.BlockStmt:
			for _, s := range x.Statements {
				visit(s, false)
			}
		}
	}
	// b.prog is a *parser.Program, not a Node, so the walk starts from its
	// top-level statements (the same entry every other pre-pass uses).
	for _, s := range b.prog.Statements {
		visit(s, false)
	}
	if err != nil {
		return KindInt, err
	}
	// An EMPTY map has no entries to learn from. Its values default to int,
	// which is exactly right: map_get returns 0 for any key, and the C
	// runtime's default for an absent key is make_int(0). So an empty map
	// read yields int 0 on both engines rather than being refused.
	return kind, nil
}

// isStringNode reports whether n is syntactically a string value, which is
// all a map's value kind needs in v1 (a literal, a string variable, or a
// concatenation of them). Anything else is an int.
func (b *Builder) isStringNode(n parser.Node) bool {
	switch x := n.(type) {
	case *parser.StringLiteral:
		return true
	case *parser.BinaryExpr:
		return x.Operator == "+" && b.isStringNode(x.Left) && b.isStringNode(x.Right)
	}
	return false
}

// Arena header layout (Phase 150B). Offsets are into the arena image.
const (
	heapCursorOff = 0 // absolute bump cursor
	heapLimitOff  = 8 // absolute end of the arena
	heapHeaderLen = 16
	// heapMinSize floors the computed arena bound so trivial programs get a
	// usable arena without the bound arithmetic having to be exact.
	heapMinSize = 1024
)

// scanValueUsage is the Phase-150A/150B whole-unit pre-pass. It answers the
// two questions that must be settled before any code is emitted:
//
//   - may a float value exist? (gates print_float)
//   - does the program concatenate strings, and how large must the heap
//     arena be so no allocation can ever exhaust it? (gates alloc, the
//     string-concat frame area, and the writable data segment)
//
// Both have to be pre-passes because emitHelpers runs before any body, and
// because the frame layout needs the answer before it can assign offsets.
//
// The float criterion is "a float literal or a float annotation appears
// anywhere", a superset of "some print can actually print a float": a float
// value can only originate at one of those two roots, because exprKind
// derives float from a literal, from a float-typed variable/parameter, or
// from a call whose inferred return kind is float ΓÇö and that inference
// bottoms out in the same two roots.
//
// The arena bound is a true upper bound on every runtime allocation, which is
// what makes the Int3-on-exhaustion path unreachable for any program that
// compiles. A site whose operands are both string literals needs exactly
// len(l)+len(r) bytes. Any other site is bounded by the program's total
// literal byte count: every string value in such a program is either a
// literal or a concatenation of literals, so no value can be longer than
// all the literal bytes put together.
// scanStructUsage reports whether the program assigns a string FIELD of a
// record (Phase 150B3b). Such a program needs the string staging area so the
// (ptr, len) pair survives the record-base reload between the two stores.
//
// It is a syntactic pre-pass on purpose. A field assignment is
// `rec.field = <string expr>`, and a StringLiteral on the right of a `.`
// assignment is unambiguous without any type inference -- the string fields of
// a record are the only thing that shape can mean. Any OTHER right-hand side
// reaches the same path only when the field really is a string, and that
// program's own string operations (concatenation, comparison) already reserve
// the area.
func scanStructUsage(prog *parser.Program) (usesStrField bool) {
	// Declared first because the literal test recurses into `a + "b"`.
	var hasStrLiteral func(n parser.Node) bool
	hasStrLiteral = func(n parser.Node) bool {
		if n == nil {
			return false
		}
		if _, ok := n.(*parser.StringLiteral); ok {
			return true
		}
		be, ok := n.(*parser.BinaryExpr)
		if !ok || be.Operator != "+" {
			return false
		}
		return hasStrLiteral(be.Left) || hasStrLiteral(be.Right)
	}
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil || usesStrField {
			return
		}
		switch x := n.(type) {
		case *parser.ExprStmt:
			if be, ok := x.Expression.(*parser.BinaryExpr); ok && be.Operator == "=" {
				if _, isDot := be.Left.(*parser.DotExpr); isDot && hasStrLiteral(be.Right) {
					usesStrField = true
					return
				}
			}
			walkExpr(x.Expression)
		case *parser.VarDeclStmt:
			walkExpr(x.Value)
		case *parser.PrintStmt:
			walkExpr(x.Value)
		case *parser.ReturnStmt:
			walkExpr(x.Value)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.DotExpr:
			walkExpr(x.Left)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		case *parser.StructLiteral:
			for _, f := range x.Fields {
				walkExpr(f)
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			default:
				walkExpr(s)
			}
		}
	}
	walkStmts(prog.Statements)
	return usesStrField
}

// scanMapUsage is the Phase-150B3c map pre-pass. It answers two questions the
// layout and emission passes must not guess at:
//
//   - does the program use a map at all? (gates the map helpers)
//   - how large must the arena be, and what capacity must each map header
//     carry, so that no insertion can ever exceed a map's capacity?
//
// The capacity bound is a PROOF, not an estimate. A map literal creates
// `len(keys)` entries, and each distinct `m[k] = v` site in the program can add
// at most one more. So no single map can ever exceed
//
//	max(literal entries) + (number of insert sites)
//
// entries, and sizing EVERY map to that maximum is sufficient. It over-allocates
// when a program has many small maps, which costs arena bytes but removes any
// need to prove which map a given insert targets -- the same deliberate
// over-approximation the concat arena bound makes.
//
// Insertion inside a loop is the one shape this cannot bound: the same site
// executes an unbounded number of times. Like push(), that is refused loudly
// (mapInLoop) rather than allowed to exhaust the arena mid-run.
func scanMapUsage(prog *parser.Program) (usesMap bool, inLoop bool, capacity, heapBytes int) {
	maxLit, insertSites := 0, 0
	isMapIndex := func(n parser.Node) bool {
		ix, ok := n.(*parser.IndexExpr)
		if !ok {
			return false
		}
		_, isVar := ix.Left.(*parser.Identifier)
		return isVar
	}
	var walkExpr func(n parser.Node, depth int)
	walkExpr = func(n parser.Node, depth int) {
		if n == nil {
			return
		}
		if ml, ok := n.(*parser.MapLiteral); ok {
			usesMap = true
			if len(ml.Keys) > maxLit {
				maxLit = len(ml.Keys)
			}
			for _, k := range ml.Keys {
				walkExpr(k, depth)
			}
			for _, v := range ml.Values {
				walkExpr(v, depth)
			}
			return
		}
		if ix, ok := n.(*parser.IndexExpr); ok && isMapIndex(ix) {
			usesMap = true
			walkExpr(ix.Left, depth)
			walkExpr(ix.Index, depth)
			return
		}
		switch x := n.(type) {
		case *parser.BinaryExpr:
			walkExpr(x.Left, depth)
			walkExpr(x.Right, depth)
		case *parser.UnaryExpr:
			walkExpr(x.Operand, depth)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a, depth)
			}
		case *parser.SliceExpr:
			walkExpr(x.Target, depth)
			walkExpr(x.Start, depth)
			walkExpr(x.End, depth)
		case *parser.DotExpr:
			walkExpr(x.Left, depth)
		}
	}
	var walkStmts func(stmts []parser.Node, depth int)
	walkStmts = func(stmts []parser.Node, depth int) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body, depth)
			case *parser.VarDeclStmt:
				walkExpr(x.Value, depth)
			case *parser.PrintStmt:
				walkExpr(x.Value, depth)
			case *parser.ExprStmt:
				// `m[k] = v` is an insertion; in a loop it is unbounded.
				if be, ok := x.Expression.(*parser.BinaryExpr); ok && be.Operator == "=" {
					if isMapIndex(be.Left) {
						usesMap = true
						insertSites++
						if depth > 0 {
							inLoop = true
						}
					}
				}
				walkExpr(x.Expression, depth)
			case *parser.ReturnStmt:
				walkExpr(x.Value, depth)
			case *parser.IfStmt:
				walkExpr(x.Condition, depth)
				walkStmts(x.Consequence, depth)
				walkStmts(x.Alternative, depth)
			case *parser.WhileStmt:
				walkExpr(x.Condition, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForStmt:
				walkExpr(x.Condition, depth)
				walkExpr(x.Init, depth)
				walkExpr(x.Post, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForInStmt:
				walkExpr(x.Iter, depth)
				walkStmts(x.Body, depth+1)
			case *parser.BlockStmt:
				walkStmts(x.Statements, depth)
			}
		}
	}
	walkStmts(prog.Statements, 0)
	if !usesMap {
		return false, false, 0, 0
	}
	// Every map gets the global maximum, so no insert can ever overflow one.
	capacity = maxLit + insertSites
	// Arena bytes: every map literal allocates a header plus `capacity`
	// entries. Counting each literal site separately is an upper bound (a
	// literal executes at most once per entry to the enclosing function).
	literals := 0
	var countLits func(n parser.Node)
	countLits = func(n parser.Node) {
		if _, ok := n.(*parser.MapLiteral); ok {
			literals++
		}
	}
	var walkCount func(stmts []parser.Node)
	walkCount = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkCount(x.Body)
			case *parser.VarDeclStmt:
				countLits(x.Value)
			case *parser.PrintStmt:
				countLits(x.Value)
			case *parser.ExprStmt:
				countLits(x.Expression)
			case *parser.ReturnStmt:
				countLits(x.Value)
			case *parser.IfStmt:
				walkCount(x.Consequence)
				walkCount(x.Alternative)
			case *parser.WhileStmt:
				walkCount(x.Body)
			case *parser.ForStmt:
				walkCount(x.Body)
			case *parser.ForInStmt:
				walkCount(x.Body)
			case *parser.BlockStmt:
				walkCount(x.Statements)
			}
		}
	}
	walkCount(prog.Statements)
	heapBytes = literals * (mapHeaderBytes + capacity*mapEntryBytes)
	return true, inLoop, capacity, heapBytes
}

func scanValueUsage(prog *parser.Program) (usesFloat, usesConcat, usesStrEq, usesStrSlice, usesPush, pushInLoop, concatInLoop bool, heapSize int) {
	var concatSites, concatHeap int
	concatSites, concatHeap, concatInLoop = scanConcatSites(prog)
	usesConcat = concatSites > 0
	heapSize = concatHeap
	usesStrEq = false
	strNames := collectStringNames(prog)
	usesStrEq, usesStrSlice = scanStringViewOps(prog, strNames)
	pushSites, maxArrLit, pushInLoop := scanPushSites(prog)
	usesPush = pushSites > 0
	// v1.2.9: split() allocates a string array in the heap arena.
	usesSplit := false
	var scanSplit func(parser.Node)
	scanSplit = func(n parser.Node) {
		if n == nil { return }
		switch x := n.(type) {
		case *parser.CallExpr:
			if x.Module == "" && !x.IsCFunc && (x.Function == "split" || x.Function == "str_split") {
				usesSplit = true
			}
			for _, a := range x.Args { scanSplit(a) }
		case *parser.VarDeclStmt:
			scanSplit(x.Value)
		case *parser.ExprStmt:
			scanSplit(x.Expression)
		case *parser.PrintStmt:
			scanSplit(x.Value)
		case *parser.ReturnStmt:
			scanSplit(x.Value)
		case *parser.BinaryExpr:
			scanSplit(x.Left); scanSplit(x.Right)
		case *parser.UnaryExpr:
			scanSplit(x.Operand)
		case *parser.IfStmt:
			scanSplit(x.Condition); 
			for _, s := range x.Consequence { scanSplit(s) }
			for _, s := range x.Alternative { scanSplit(s) }
		case *parser.WhileStmt:
			scanSplit(x.Condition)
			for _, s := range x.Body { scanSplit(s) }
		case *parser.ForStmt:
			if x.Init != nil { scanSplit(x.Init) }
			scanSplit(x.Condition)
			if x.Post != nil { scanSplit(x.Post) }
			for _, s := range x.Body { scanSplit(s) }
		}
	}
	for _, st := range prog.Statements {
		if fd, ok := st.(*parser.FuncDecl); ok {
			for _, s := range fd.Body { scanSplit(s) }
		}
	}
	if usesSplit && heapSize < heapMinSize {
		heapSize = heapMinSize
	}
	if usesPush {
		// Arena bound for pushes: site i of a chain sees at most
		// (largest literal length + i) elements, so the sum over all sites is
		// bounded by pushSites * (maxArrLit + pushSites) 8-byte elements. A
		// push inside a loop is refused outright, so no site can execute more
		// than once and the bound holds.
		heapSize = pushSites * (maxArrLit + pushSites) * 8
		if heapSize < heapMinSize {
			heapSize = heapMinSize
		}
	}

	// A separate, float-only walk: unlike the concat search it has no
	// type inference to do, and keeping the two concerns apart means a
	// bug in string classification can never suppress float detection.
	//
	// Phase 150B3b: a declared `float` FIELD is a float root too. A record
	// holding one can be printed or read without any float literal ever
	// appearing in a statement (`let r = R { x: p.y }` and then `print(p.y)`),
	// so without this the program would call an un-emitted print_float.
	// Any declaration is enough: this gate only decides whether to EMIT the
	// formatter, and an unused formatter costs bytes, never correctness.
	if hasFloatField(prog) {
		usesFloat = true
	}
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *parser.Float64Literal:
			usesFloat = true
			return
		case *parser.VarDeclStmt:
			if x.Type == "float" {
				usesFloat = true
				return
			}
			walkExpr(x.Value)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				for _, pt := range x.ParamTypes {
					if pt == "float" {
						usesFloat = true
					}
				}
				walkStmts(x.Body)
			case *parser.VarDeclStmt:
				walkExpr(x)
			case *parser.PrintStmt:
				walkExpr(x.Value)
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.ReturnStmt:
				walkExpr(x.Value)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			}
		}
	}
	walkStmts(prog.Statements)
	return usesFloat, usesConcat, usesStrEq, usesStrSlice, usesPush, pushInLoop, concatInLoop, heapSize
}

// scanPushSites counts push() call sites, records the largest array-literal
// length in the program, and flags any push reached from inside a loop.
//
// The loop flag is the honest bound: a push inside a `while`/`for`/`for-in`
// body can execute an unbounded number of times, so no compile-time arena
// size can cover it. Rather than let a program run out of arena and trap, the
// caller turns the flag into a precise K145 (checkPushLoop).
func scanPushSites(prog *parser.Program) (sites, maxLit int, inLoop bool) {
	isPush := func(n parser.Node) bool {
		c, ok := n.(*parser.CallExpr)
		return ok && c.Function == "push"
	}
	var walkExpr func(n parser.Node, depth int)
	walkExpr = func(n parser.Node, depth int) {
		if n == nil {
			return
		}
		if isPush(n) {
			sites++
			if depth > 0 {
				inLoop = true
			}
		}
		if lit, ok := n.(*parser.ArrayLiteral); ok {
			if len(lit.Elements) > maxLit {
				maxLit = len(lit.Elements)
			}
			for _, e := range lit.Elements {
				walkExpr(e, depth)
			}
			return
		}
		switch x := n.(type) {
		case *parser.BinaryExpr:
			walkExpr(x.Left, depth)
			walkExpr(x.Right, depth)
		case *parser.UnaryExpr:
			walkExpr(x.Operand, depth)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a, depth)
			}
		case *parser.IndexExpr:
			walkExpr(x.Left, depth)
			walkExpr(x.Index, depth)
		case *parser.SliceExpr:
			walkExpr(x.Target, depth)
			walkExpr(x.Start, depth)
			walkExpr(x.End, depth)
		}
	}
	var walkStmts func(stmts []parser.Node, depth int)
	walkStmts = func(stmts []parser.Node, depth int) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body, depth)
			case *parser.VarDeclStmt:
				walkExpr(x.Value, depth)
			case *parser.PrintStmt:
				walkExpr(x.Value, depth)
			case *parser.ExprStmt:
				walkExpr(x.Expression, depth)
			case *parser.ReturnStmt:
				walkExpr(x.Value, depth)
			case *parser.IfStmt:
				walkExpr(x.Condition, depth)
				// A conditional body is not a loop: a push there runs at most
				// once per entry, which the site count already covers.
				walkStmts(x.Consequence, depth)
				walkStmts(x.Alternative, depth)
			case *parser.WhileStmt:
				walkExpr(x.Condition, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForStmt:
				walkExpr(x.Condition, depth)
				walkExpr(x.Init, depth)
				walkExpr(x.Post, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForInStmt:
				walkExpr(x.Iter, depth)
				walkStmts(x.Body, depth+1)
			case *parser.BlockStmt:
				walkStmts(x.Statements, depth)
			}
		}
	}
	walkStmts(prog.Statements, 0)
	return sites, maxLit, inLoop
}

// scanConcatSites finds every string-concatenation site and returns how many
// there are plus a provably sufficient arena size.
//
// A site is a `+` whose two operands are both strings, so the pre-pass needs
// a (syntactic) string classifier. It is deliberately conservative in the
// *safe* direction: anything it cannot prove is a string is treated as not a
// string, so it never invents a concat site that emission would not make ΓÇö
// which would cost a needless writable segment. A missed site is the
// dangerous direction, so emitStrConcat also refuses loudly if it is ever
// reached with no arena (see its heapSize guard).
// stringFieldNames returns every field name that is declared `string` in any
// struct in the program (Phase 150B3b).
//
// The three syntactic string classifiers (scanConcatSites, collectStringNames,
// scanStringViewOps) all need to answer "is `rec.label` a string?" and none of
// them resolves record types -- deliberately, because they run BEFORE layout
// and must never depend on it. They are documented as conservative in the safe
// direction: anything they cannot prove is a string is treated as not-a-string,
// so they never invent a site emission would not make. This helper supplies a
// SUPERSET (a field name that is a string field of ANY declared struct counts
// as a string), which keeps that direction safe: over-detection only reserves an
// arena or a staging area that the program may not end up needing, while a
// missed site would reach emission with no arena and is caught loudly there.
func stringFieldNames(prog *parser.Program) map[string]bool {
	names := map[string]bool{}
	for _, stmt := range prog.Statements {
		sd, ok := stmt.(*parser.StructDeclStmt)
		if !ok {
			continue
		}
		for _, f := range sd.Fields {
			if f.Type == "string" {
				names[f.Name] = true
			}
		}
	}
	return names
}

// hasFloatField reports whether any struct in the program declares a `float`
// field (Phase 150B3b). It is the float-gate counterpart of
// stringFieldNames: a float value can originate in a float literal, a float
// annotation, OR a float field, and the pre-pass that decides whether to emit
// print_float must see all three roots or a record program would call an
// un-emitted helper.
func hasFloatField(prog *parser.Program) bool {
	for _, stmt := range prog.Statements {
		sd, ok := stmt.(*parser.StructDeclStmt)
		if !ok {
			continue
		}
		for _, f := range sd.Fields {
			if f.Type == "float" {
				return true
			}
		}
	}
	return false
}

// isStrFieldDot reports whether a `x.y` expression reads a string field, using
// the superset above. A non-identifier receiver can never be a record in
// 150B3b, so it is not a string field.
func isStrFieldDot(strFields map[string]bool, n parser.Node) bool {
	d, ok := n.(*parser.DotExpr)
	if !ok {
		return false
	}
	if _, ok := d.Left.(*parser.Identifier); !ok {
		return false
	}
	return strFields[d.Right]
}

// scanConcatInLoopFuncs reports which functions contain a string '+'
// reached from a loop body. The bound argument for refusing concat in a loop
// is per-site (each site runs at most once), so the refusal must be keyed by
// the function whose emission would perform the concat -- a concat in an
// UNCALLED function must not poison a different function's emission.
func scanConcatInLoopFuncs(prog *parser.Program) map[string]bool {
	out := map[string]bool{}
	var exprHasConcat func(parser.Node) bool
	exprHasConcat = func(n parser.Node) bool {
		switch x := n.(type) {
		case *parser.BinaryExpr:
			if x.Operator == "+" {
				return true
			}
			return exprHasConcat(x.Left) || exprHasConcat(x.Right)
		case *parser.CallExpr:
			for _, a := range x.Args {
				if exprHasConcat(a) {
					return true
				}
			}
		case *parser.UnaryExpr:
			return exprHasConcat(x.Operand)
		case *parser.IndexExpr:
			return exprHasConcat(x.Left) || exprHasConcat(x.Index)
		}
		return false
	}
	var walkStmts func([]parser.Node, int, *bool)
	walkStmts = func(stmts []parser.Node, depth int, found *bool) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.VarDeclStmt:
				if depth > 0 && exprHasConcat(x.Value) {
					*found = true
				}
			case *parser.ExprStmt:
				if depth > 0 && exprHasConcat(x.Expression) {
					*found = true
				}
			case *parser.PrintStmt:
				if x.Value != nil && depth > 0 && exprHasConcat(x.Value) {
					*found = true
				}
			case *parser.ReturnStmt:
				if x.Value != nil && depth > 0 && exprHasConcat(x.Value) {
					*found = true
				}
			case *parser.IfStmt:
				walkStmts(x.Consequence, depth, found)
				walkStmts(x.Alternative, depth, found)
			case *parser.WhileStmt:
				walkStmts(x.Body, depth+1, found)
			case *parser.ForStmt:
				walkStmts(x.Body, depth+1, found)
			case *parser.ForInStmt:
				walkStmts(x.Body, depth+1, found)
			case *parser.BlockStmt:
				walkStmts(x.Statements, depth, found)
			}
		}
	}
	for _, st := range prog.Statements {
		fd, ok := st.(*parser.FuncDecl)
		if !ok {
			continue
		}
		found := false
		walkStmts(fd.Body, 0, &found)
		if found {
			out[fd.Name] = true
		}
	}
	return out
}

func scanConcatSites(prog *parser.Program) (sites, heapSize int, inLoop bool) {
	strNames := map[string]bool{}
	strFields := stringFieldNames(prog)
	// strKind reports whether n is a string-typed expression, using the
	// names gathered so far.
	var strKind func(n parser.Node) bool
	strKind = func(n parser.Node) bool {
		switch x := n.(type) {
		case *parser.StringLiteral:
			return true
		case *parser.Identifier:
			return strNames[x.Name]
		case *parser.DotExpr:
			// Phase 150B3b: a string FIELD is a string value.
			return isStrFieldDot(strFields, x)
		case *parser.BinaryExpr:
			return x.Operator == "+" && strKind(x.Left) && strKind(x.Right)
		case *parser.CallExpr:
			// A call is treated as a string when any string is passed to
			// it: in v1 the only such shape is a string-returning helper,
			// and misclassifying the other way round would be the loud,
			// detected case (emitStrConcat's own kind check).
			for _, a := range x.Args {
				if strKind(a) {
					return true
				}
			}
			return false
		}
		return false
	}
	// Seed from `x string` parameters, then learn bindings, repeating until
	// stable so a binding used by a later binding resolves regardless of
	// ordering.
	seeded := false
	totalLit := 0
	var countExpr func(n parser.Node, depth int)
	countExpr = func(n parser.Node, depth int) {
		switch x := n.(type) {
		case *parser.StringLiteral:
			totalLit += len(x.Value)
		case *parser.BinaryExpr:
			if x.Operator == "+" && strKind(x.Left) && strKind(x.Right) {
				sites++
				// Phase 152-A: a concat reached from a loop body can execute
				// once per iteration, so the sites*totalLit arena bound below
				// does not hold for it. Recorded, then refused by name in
				// emitStrConcat -- the same rule scanPushSites applies to push().
				if depth > 0 {
					inLoop = true
				}
			}
			countExpr(x.Left, depth)
			countExpr(x.Right, depth)
		case *parser.UnaryExpr:
			countExpr(x.Operand, depth)
		case *parser.CallExpr:
			for _, a := range x.Args {
				countExpr(a, depth)
			}
		case *parser.IndexExpr:
			countExpr(x.Left, depth)
			countExpr(x.Index, depth)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				countExpr(e, depth)
			}
		case *parser.VarDeclStmt:
			if strKind(x.Value) {
				strNames[x.Name] = true
			}
			countExpr(x.Value, depth)
		}
	}
	var walkStmts func(stmts []parser.Node, depth int)
	walkStmts = func(stmts []parser.Node, depth int) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				for i, pt := range x.ParamTypes {
					if pt == "string" && i < len(x.Params) {
						strNames[x.Params[i]] = true
					}
				}
				walkStmts(x.Body, depth)
			case *parser.VarDeclStmt:
				countExpr(x, depth)
			case *parser.PrintStmt:
				countExpr(x.Value, depth)
			case *parser.ExprStmt:
				countExpr(x.Expression, depth)
			case *parser.ReturnStmt:
				countExpr(x.Value, depth)
			case *parser.IfStmt:
				countExpr(x.Condition, depth)
				// A conditional body is NOT a loop: a concat there runs at most
				// once per entry, which the site count already bounds. Same
				// rule scanPushSites applies to push().
				walkStmts(x.Consequence, depth)
				walkStmts(x.Alternative, depth)
			case *parser.WhileStmt:
				countExpr(x.Condition, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForStmt:
				countExpr(x.Condition, depth)
				countExpr(x.Init, depth)
				countExpr(x.Post, depth)
				walkStmts(x.Body, depth+1)
			case *parser.ForInStmt:
				countExpr(x.Iter, depth)
				walkStmts(x.Body, depth+1)
			case *parser.BlockStmt:
				walkStmts(x.Statements, depth)
			}
		}
	}
	for pass := 0; pass < 8; pass++ {
		before := len(strNames)
		walkStmts(prog.Statements, 0)
		if seeded && len(strNames) == before {
			break
		}
		seeded = true
	}
	if sites > 0 {
		// Every string value in a concatenating program is a literal or a
		// concatenation of literals, so no value can be longer than the
		// program's total literal bytes. sites * totalLit therefore bounds
		// the sum of all runtime allocations, which is what makes the
		// allocator's exhaustion trap unreachable for a program that
		// compiles.
		//
		// Phase 152-A: that argument assumes each concat site executes AT MOST
		// ONCE, and only a site outside every loop can promise that. A concat
		// reached from a loop body can execute once per iteration, so the
		// bound is not an upper bound at all and the arena would be exhausted
		// mid-loop, trapping at an arbitrary iteration. Such a program is
		// refused by name (emitStrConcat) rather than compiled into a trap,
		// exactly as push() inside a loop is refused.
		heapSize = sites * totalLit
		if heapSize < heapMinSize {
			heapSize = heapMinSize
		}
	}
	return sites, heapSize, inLoop
}

// collectStringNames returns every name bound to a string value, so the
// pre-passes can classify a `+` or a `==` by operand type. It seeds from
// `x string` parameters, then learns bindings, repeating until the set stops
// growing so ordering between bindings never affects the answer.
func collectStringNames(prog *parser.Program) map[string]bool {
	strNames := map[string]bool{}
	strFields := stringFieldNames(prog)
	var strKind func(n parser.Node) bool
	strKind = func(n parser.Node) bool {
		switch x := n.(type) {
		case *parser.StringLiteral:
			return true
		case *parser.Identifier:
			return strNames[x.Name]
		case *parser.DotExpr:
			// Phase 150B3b: a string FIELD is a string value.
			return isStrFieldDot(strFields, x)
		case *parser.BinaryExpr:
			return x.Operator == "+" && strKind(x.Left) && strKind(x.Right)
		case *parser.CallExpr:
			// A call counts as a string when any string is passed to it: in
			// v1 the only such shape is a string-returning helper. The
			// dangerous direction (missing a site) is covered by the loud
			// guards in emitStrConcat and emitStrEqCond.
			for _, a := range x.Args {
				if strKind(a) {
					return true
				}
			}
			return false
		}
		return false
	}
	// Only *statements* matter here: a `let` binding is a statement, so no
	// expression position can introduce a new string name and the walk does
	// not need to descend into expressions at all.
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				for i, pt := range x.ParamTypes {
					if pt == "string" && i < len(x.Params) {
						strNames[x.Params[i]] = true
					}
				}
				walkStmts(x.Body)
			case *parser.VarDeclStmt:
				if strKind(x.Value) {
					strNames[x.Name] = true
				}
			case *parser.IfStmt:
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			}
		}
	}
	for pass := 0; pass < 8; pass++ {
		before := len(strNames)
		walkStmts(prog.Statements)
		if len(strNames) == before {
			break
		}
	}
	return strNames
}

// scanStringViewOps reports which string operations that only *read* bytes
// (and so need the string staging area but no heap) the program uses: string
// equality/inequality, and string slicing.
func scanStringViewOps(prog *parser.Program, strNames map[string]bool) (eq, slice bool) {
	strFields := stringFieldNames(prog)
	var strKind func(n parser.Node) bool
	strKind = func(n parser.Node) bool {
		switch x := n.(type) {
		case *parser.StringLiteral:
			return true
		case *parser.Identifier:
			return strNames[x.Name]
		case *parser.DotExpr:
			// Phase 150B3b: a string FIELD is a string value, so comparing
			// or slicing one needs the same staging area.
			return isStrFieldDot(strFields, x)
		case *parser.BinaryExpr:
			return x.Operator == "+" && strKind(x.Left) && strKind(x.Right)
		case *parser.CallExpr:
			for _, a := range x.Args {
				if strKind(a) {
					return true
				}
			}
			return false
		}
		return false
	}
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil || (eq && slice) {
			return
		}
		switch x := n.(type) {
		case *parser.SliceExpr:
			if strKind(x.Target) {
				slice = true
			}
		case *parser.BinaryExpr:
			if (x.Operator == "==" || x.Operator == "!=") && strKind(x.Left) && strKind(x.Right) {
				eq = true
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				// Phase 150B2 fix. prog.Statements holds FuncDecls, so
				// without this case this walker never descends into a
				// function body and always reports eq=false, slice=false.
				// strTemp is then never reserved, so it stays 0 -- the first
				// local's own slot -- and emitStrEqCond stages its operands
				// straight over the compared local. A comparison inside a
				// loop therefore clobbers that local, and the second
				// iteration compares against corrupted bytes, so `s == "ab"`
				// holds only on the first pass. Every other statement
				// walker in this file has this case; this one was the
				// outlier.
				walkStmts(x.Body)

			case *parser.VarDeclStmt:
				walkExpr(x.Value)
			case *parser.PrintStmt:
				walkExpr(x.Value)
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.ReturnStmt:
				walkExpr(x.Value)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			}
		}
	}
	walkStmts(prog.Statements)
	return eq, slice
}

// loopTgt records a loop's jump targets for break/continue (Phase 148).
type loopTgt struct {
	brk  string // break jumps here (past the loop)
	cont string // continue jumps here (condition check / post statement)
}

// fresh returns a program-unique label (Emitter.Mark panics on duplicates,
// so control-flow labels can never be a bare fixed string).
// reachableFuncs returns the set of function names actually reachable from
// main, including main itself. A call in any statement or expression adds its
// callee, and the walk repeats until no new name appears (cycles terminate).
// Builtins and module-qualified calls have no local FuncDecl and are ignored.
func (b *Builder) reachableFuncs(prog *parser.Program) map[string]bool {
	byName := map[string]*parser.FuncDecl{}
	for _, st := range prog.Statements {
		if fd, ok := st.(*parser.FuncDecl); ok {
			byName[fd.Name] = fd
		}
	}
	out := map[string]bool{"main": true}
	changed := true
	for changed {
		changed = false
		for name := range out {
			fd := byName[name]
			if fd == nil {
				continue
			}
			for _, called := range callsIn(fd.Body) {
				if !out[called] && byName[called] != nil {
					out[called] = true
					changed = true
				}
			}
		}
	}
	return out
}

// callsIn walks a statement list and returns every bare call name it contains.
func callsIn(stmts []parser.Node) []string {
	var out []string
	var walkExpr func(parser.Node)
	walkExpr = func(e parser.Node) {
		switch x := e.(type) {
		case *parser.CallExpr:
			if x.Module == "" && !x.IsCFunc {
				out = append(out, x.Function)
			}
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.StructLiteral:
			for _, f := range x.Fields {
				walkExpr(f)
			}
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		case *parser.MapLiteral:
			for _, k := range x.Keys {
				walkExpr(k)
			}
			for _, v := range x.Values {
				walkExpr(v)
			}
		}
	}
	var walk func([]parser.Node)
	walk = func(list []parser.Node) {
		for _, s := range list {
			switch x := s.(type) {
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.PrintStmt:
				if x.Value != nil {
					walkExpr(x.Value)
				}
			case *parser.ReturnStmt:
				if x.Value != nil {
					walkExpr(x.Value)
				}
			case *parser.VarDeclStmt:
				if x.Value != nil {
					walkExpr(x.Value)
				}
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walk(x.Consequence)
				walk(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walk(x.Body)
			case *parser.ForStmt:
				if x.Init != nil {
					walk([]parser.Node{x.Init})
				}
				walkExpr(x.Condition)
				if x.Post != nil {
					walk([]parser.Node{x.Post})
				}
				walk(x.Body)
			case *parser.BlockStmt:
				walk(x.Statements)
			}
		}
	}
	walk(stmts)
	return out
}
func (b *Builder) fresh(prefix string) string {
	b.uid++
	return fmt.Sprintf("%s$%d", prefix, b.uid)
}

// CompileProgram lowers prog to a linked static Linux executable image
// (the Phase-145 default; CompileProgramForOS selects the OS).
func CompileProgram(prog *parser.Program) ([]byte, error) {
	return CompileProgramForOS(prog, OSLinux)
}

// CompileProgramForOS lowers prog to a linked static executable image
// for the named OS ("linux", "windows", "macos"): one encoder and one
// lowering feed per-OS containers, syscall numbers (or the kernel32
// boundary on Windows) and entry tails. Anything else is a K145 error.
func CompileProgramForOS(prog *parser.Program, osName string) ([]byte, error) {
	return CompileProgramForOSSource(prog, osName, "")
}

// CompileProgramForOSSource is CompileProgramForOS with the originating
// .kark path, needed only by the Phase-152-B0 runtime-error diagnostic, which
// carries `file:line`. An empty sourceFile (every pre-152-B0 caller) means no
// diagnostic can name a location, and the emitted bytes are unchanged.
//
// The basename semantics deliberately mirror the C23 generator's
// sourceBaseC() -- filepath.Base -- so a native and a C23 build of the same
// file produce identical diagnostic text.
func CompileProgramForOSSource(prog *parser.Program, osName, sourceFile string) ([]byte, error) {
	b := newBuilder()
	b.goos = osName
	if sourceFile != "" {
		b.sourceFile = filepath.Base(sourceFile)
	}
	b.usesRuntimeError = scanRuntimeErrorUsage(prog)
	b.usesTrim, b.usesHexDecode, b.usesBase64Encode, b.usesBase64Decode, b.usesSHA256, b.stringCodecSites, b.stringCodecMaxIn = scanStringCodecs(prog)
	// Phase 152-B1: the two decoding codecs raise Phase-100 runtime errors, so
	// a program that only calls them still needs the reporter. scanRuntimeErrorUsage
	// looks for index expressions, which such a program has none of.
	b.usesRuntimeError = b.usesRuntimeError || b.usesHexDecode || b.usesBase64Decode
	// Phase 152-B1: arena bound for the codec builtins. Three of the four
	// allocate a result string; trim is a view and allocates nothing.
	//
	// The bound reuses concat's closure argument: in a closed program every
	// string value derives from literals, so no input can be longer than the
	// total literal bytes. Each result is at most twice its input (base64
	// encode is the worst case at 4/3; hex decode is 1/2, base64 decode is
	// 3/4), so sites * 2 * totalLiteralBytes + a terminator slack is an upper
	// bound for all of them. Being an over-estimate is safe here: the arena
	// only has to be large enough, and its exhaustion trap must stay
	// unreachable for a program that compiles.
	if b.stringCodecSites > 0 {
		b.codecArenaBytes = b.stringCodecSites * (2*b.stringCodecMaxIn + 16)
	}
	// Phase 152-B2: sha256_hex allocates a FIXED 65 bytes (64 hex digits plus
	// the NUL) regardless of its input length, so the proportional codec bound
	// above does NOT cover it -- for a one-byte input that formula yields 18
	// bytes against a real 65-byte allocation, and the allocator's exhaustion
	// trap would fire mid-run. The fixed cost is added per site instead.
	if b.usesSHA256 {
		b.codecArenaBytes += 65 * sha256CallSites(prog)
	}
	switch osName {
	case OSLinux, OSWindows, OSMacOS:
	default:
		return nil, fmt.Errorf("error[K145]: unsupported native OS '%s' (want linux, windows or macos)", osName)
	}
	for _, stmt := range prog.Statements {
		if fd, ok := stmt.(*parser.FuncDecl); ok {
			if b.funcs[fd.Name] {
				return nil, fmt.Errorf("error[K145]: duplicate function '%s'", fd.Name)
			}
			b.funcs[fd.Name] = true
			b.ftab[fd.Name] = fd
		}
	}
	if !b.funcs["main"] {
		return nil, fmt.Errorf("error[K145]: no 'main' function for native target")
	}
	// Phase 150B3b: collect `type X struct {...}` declarations and lay each one
	// out before anything else, because a parameter annotation and a struct
	// literal both have to resolve to a layout before a frame is sized.
	if err := b.collectStructs(prog); err != nil {
		return nil, err
	}
	// Phase 148: string-return inference for the whole unit before any
	// emission (callers need callee kinds; see retKindOf).
	for name := range b.ftab {
		if _, err := b.retKindOf(name); err != nil {
			return nil, err
		}
	}
	b.usesFloat, b.usesConcat, b.usesStrEq, b.usesStrSlice, b.usesPush, b.pushInLoop, b.concatInLoop, b.heapSize = scanValueUsage(prog)
	b.concatInLoopFuncs = scanConcatInLoopFuncs(prog)
	// Phase 150B3b: a string-field assignment needs the string staging area
	// (and no heap). Kept as its own pre-pass so the record path cannot
	// silently depend on a string flag some other feature happened to set.
	b.usesStrField = scanStructUsage(prog)
	// Phase 150B3c: maps. The map arena requirement is ADDITIVE with the
	// string one, so it is added rather than replacing it.
	mapUses, mapLoop, mapCap, mapHeap := scanMapUsage(prog)
	if mapUses {
		b.usesMap = true
		b.mapInLoop = mapLoop
		b.mapCap = mapCap
		b.heapSize += mapHeap
	}
	// The codec arena requirement is ADDITIVE for the same reason the map one
	// is. This was MISSING when the codecs were first written: codecArenaBytes
	// was computed by the pre-pass but never applied, so a program whose only
	// allocation was a byte-transforming codec had heapSize == 0, the alloc
	// helper was never emitted, and the codec's `call alloc` panicked at link
	// with an undefined label.
	b.heapSize += b.codecArenaBytes
	b.emitHelpers()
	// Emit only the functions reachable from main. The C backend emits every
	// top-level function, but the assembled stdlib_v2 unit carries helpers that
	// the entry program never calls -- including ones whose bodies use a
	// construct the native backend deliberately refuses (concat inside a
	// loop). Emitting dead code must not fail a build that never reaches it.
	reachable := b.reachableFuncs(prog)
	for _, stmt := range prog.Statements {
		if fd, ok := stmt.(*parser.FuncDecl); ok {
			if !reachable[fd.Name] {
				continue
			}
			if err := b.emitFunc(fd); err != nil {
				return nil, err
			}
		}
	}
	b.e.Mark("_start")
	if b.goos == OSWindows {
		// Alignment first: everything downstream (main's frame math,
		// every kernel32 call) assumes rsp%16==0 here. Then the
		// loader-independent bootstrap fills the IAT before main runs.
		b.e.AndRspNeg16()
		b.emitWinBootstrap()
	}
	b.e.Call("karkain_main")
	if b.goos == OSWindows {
		b.emitWindowsExit()
	} else {
		b.e.MovRegReg(RDI, RAX)
		b.e.MovRegImm32(RAX, b.sysExit())
		b.e.Syscall()
	}
	text := b.e.Bytes()
	// Phase 150B: the arena, and Phase 150D: all three containers can carry it.
	// ELF gets a second R+W PT_LOAD, PE the already-writable .idata, and
	// macOS a writable __DATA segment (increment 149 refused allocating
	// programs there by name, because its single R+X __TEXT would have faulted
	// on the first bump-cursor store).
	//
	// This is decided BEFORE the per-OS .text offset below, because each
	// container's header size depends on whether a writable segment follows.
	arenaLen := heapHeaderLen + b.heapSize
	var data []byte
	if b.heapSize > 0 {
		// The arena image: a zeroed header (the cursor self-initialises on
		// first alloc) followed by heapSize usable bytes. PE's linker reads
		// it straight off the Builder; ELF and Mach-O get it as a data segment.
		b.heap = make([]byte, arenaLen)
		data = b.heap
	}
	textOff := elfHeaderSize + progHeaderSize
	base := uint64(BaseAddr)
	switch b.goos {
	case OSMacOS:
		textOff = machoTextOffset(len(data) > 0)
		base = MachoBase
	case OSWindows:
		textOff = peTextOff
		base = PEBaseAddr
	}
	// ELF's header count depends on whether a data segment follows, so the
	// .text offset is only known now.
	if b.goos == OSLinux && len(data) > 0 {
		textOff = elfHeaderSize + progHeaderSize*2
		base = uint64(BaseAddr)
	}
	entry := textOff + b.e.labels["_start"]
	bodyEnd := textOff + len(text) + len(b.rodata)
	// The arena's absolute address, needed to resolve hpatches. For ELF it
	// is the page-aligned file offset the linker will place it at; for PE it
	// sits immediately after the import structures inside .idata; for Mach-O
	// it is the __DATA segment's vmaddr, which MachoDataOffset defines and
	// LinkMachO then places the segment at.
	heapBase := uint64(0)
	switch b.goos {
	case OSWindows:
		heapBase = uint64(PEBaseAddr+peIdataRVA) + uint64(len(buildIdata()))
	case OSMacOS:
		heapBase = machoAddr(MachoDataOffset(bodyEnd))
	default:
		heapBase = uint64(BaseAddr) + uint64(peAlignUp(bodyEnd, 0x1000))
	}
	// Windows resolves all three patch kinds inside LinkPE (rodata against
	// the .text base, IAT slots and arena addresses against .idata);
	// ELF resolves rodata and arena here.
	if b.goos == OSWindows {
		return LinkPE(b, text, b.rodata, textOff, entry)
	}
	roBase := base + uint64(textOff) + uint64(len(text))
	out := append([]byte{}, text...)
	resolve := func(p addrPatch, bse uint64) {
		v := bse + p.roOff
		out[p.pos] = byte(v)
		out[p.pos+1] = byte(v >> 8)
		out[p.pos+2] = byte(v >> 16)
		out[p.pos+3] = byte(v >> 24)
		out[p.pos+4] = byte(v >> 32)
		out[p.pos+5] = byte(v >> 40)
		out[p.pos+6] = byte(v >> 48)
		out[p.pos+7] = byte(v >> 56)
	}
	for _, p := range b.patches {
		resolve(p, roBase)
	}
	for _, p := range b.hpatches {
		resolve(p, heapBase)
	}
	switch b.goos {
	case OSMacOS:
		// The rebase sites are the .text offsets of every imm64 slot that now
		// holds a link-time absolute address, so dyld slides each one.
		return LinkMachO(out, b.rodata, data, textOff, entry, machoRebaseSiteOffsets(b))
	default:
		return Link(out, b.rodata, data, textOff, entry)
	}
}

// machoRebaseSiteOffsets returns the .text offsets of every baked-in absolute
// address: the union of the .rodata patch list and the arena patch list.
//
// It is derived from the very lists the addresses were resolved from, which is
// the point. A hand-maintained inventory of "the places we bake an address"
// would be a second source of truth that could silently miss a site, and a
// missed site in a PIE is an image that loads and then reads through a pointer
// that was never slid. Deriving it makes the omission structurally impossible.
func machoRebaseSiteOffsets(b *Builder) []int {
	out := make([]int, 0, len(b.patches)+len(b.hpatches))
	for _, p := range b.patches {
		out = append(out, p.pos)
	}
	for _, p := range b.hpatches {
		out = append(out, p.pos)
	}
	return out
}

// collectStructs gathers every `type X struct {...}` declaration and lays it
// out, then validates the parameter annotations that name a type.
//
// This runs before any function is laid out because both the layout pass (a
// record parameter needs no extra frame area, but its FIELD AREA is owned by
// whoever constructed the record) and the call ABI (a record argument is one
// unit) depend on knowing which parameter names a record.
//
// A parameter type that is neither `string`/`float` nor a declared struct is a
// loud K145. Guessing would be worse than refusing: an unrecognised annotation
// would silently fall through to KindInt and read a record address as a number.
func (b *Builder) collectStructs(prog *parser.Program) error {
	// Retained for the map value-kind lookup (mapValueKind), which has to
	// walk the whole program to find a map's entries.
	b.prog = prog
	for _, stmt := range prog.Statements {
		sd, ok := stmt.(*parser.StructDeclStmt)
		if !ok {
			continue
		}
		if len(sd.GenericParams) > 0 {
			return fmt.Errorf("error[K145]: generic struct '%s' is not supported on the native target", sd.Name)
		}
		if _, dup := b.structs[sd.Name]; dup {
			return fmt.Errorf("error[K145]: duplicate struct type '%s'", sd.Name)
		}
		si, err := newStructInfo(sd.Name, sd.Fields)
		if err != nil {
			return err
		}
		b.structs[sd.Name] = si
	}
	for _, stmt := range prog.Statements {
		fd, ok := stmt.(*parser.FuncDecl)
		if !ok {
			continue
		}
		for i, pt := range fd.ParamTypes {
			// An untyped parameter is an int; the parser records its type
			// as the empty string, so there is nothing to validate.
			if pt == "" {
				continue
			}
			switch pt {
			case "int", "string", "float":
				continue
			case "bool":
				// A bool is an int in the native value model (is_truthy lowers
				// it to int upstream). The C backend does the same, so a bool
				// parameter is an int parameter here.
				continue
			case "double":
				// A type alias for float used by the stdlib (e.g. std.string's
				// str_from_float). The native backend has one float kind.
				continue
			case "int[]", "string[]", "float[]":
				// Array parameters are two units (base, len) and the frame
				// layout already reserves them (program.go:4420-4436). The
				// stdlib's array_* helpers take them; accept the annotation
				// so the prescan can walk those functions.
				continue
			}
			if _, ok := b.structs[pt]; !ok {
				return fmt.Errorf("error[K145]: unknown parameter type '%s' for parameter '%s' in '%s' (want int, string, float or a declared struct type)", pt, fd.Params[i], fd.Name)
			}
			// Remember the record type per function+parameter so field
			// accesses inside the body resolve to the right layout.
			key := fd.Name + "." + fd.Params[i]
			b.structParam[key] = pt
		}
	}
	return nil
}

// structTypeOf returns the declared struct type a name holds, or "" when the
// name is not a record. It covers both a record parameter and a local bound to
// a struct literal.
func (b *Builder) structTypeOf(fname, name string) string {
	if t, ok := b.structParam[fname+"."+name]; ok {
		return t
	}
	return b.structNames[name]
}

// structOfExpr returns the declared struct type a value expression produces:
// a struct literal names its own type, and an identifier or record-returning
// call carries the type already inferred.
func (b *Builder) structOfExpr(fname string, n parser.Node) string {
	switch x := n.(type) {
	case *parser.StructLiteral:
		if _, ok := b.structs[x.TypeName]; ok {
			return x.TypeName
		}
		return ""
	case *parser.Identifier:
		return b.structTypeOf(fname, x.Name)
	case *parser.CallExpr:
		if t := b.retStruct[x.Function]; t != "" {
			return t
		}
	}
	return ""
}

func newBuilder() *Builder {
	return &Builder{e: NewEmitter(), strs: map[string]uint64{}, funcs: map[string]bool{}, ftab: map[string]*parser.FuncDecl{}, retKind: map[string]int{}, forIdx: map[*parser.ForInStmt]int{}, structs: map[string]*structInfo{}, structParam: map[string]string{}, retStruct: map[string]string{}, structNames: map[string]string{}}
}

// paramKind reports the value kind of parameter i of fd (Phase-46
// annotations `name string` / `name float`; untyped parameters are ints.
// Array parameters have no annotation syntax in 150A: a function whose
// body indexes a parameter is rejected loudly at layout (150B work).
//
// Phase 150B3b: an annotation naming a declared struct type makes the
// parameter a record (KindStruct, one unit). The struct registry lives on
// the Builder, so this is a method; a type name that is neither a builtin
// annotation nor a declared struct is reported by checkParamTypes.
func (b *Builder) paramKind(fd *parser.FuncDecl, i int) int {
	if i < len(fd.ParamTypes) {
		switch fd.ParamTypes[i] {
		case "string":
			return KindString
		case "float", "double":
			return KindFloat
		case "bool":
			return KindInt
		case "string[]":
			return KindStringArray
		case "int[]", "float[]":
			return KindArray
		}
		if _, ok := b.structs[fd.ParamTypes[i]]; ok {
			return KindStruct
		}
	}
	return KindInt
}

// nativeSocketBuiltins are the Phase-125A socket builtins. The C23 runtime
// implements them over Winsock (Windows, via -lws2_32) and BSD sockets
// elsewhere; the native backend has no socket syscall layer at all -- its only
// syscalls are write and exit -- so there is nothing to lower them onto.
var nativeSocketBuiltins = map[string]bool{
	"net_connect": true, "net_listen": true, "net_accept": true,
	"net_read": true, "net_write": true, "net_close": true,
	"net_last_error": true,
	// v1.2.45 package 5: UDP / WebSocket builtins (v1.2.21) were missing from
	// this map, so a native UDP program degraded to "undefined function
	// 'udp_send'" instead of the platform decision. Same capability boundary.
	"udp_send": true, "udp_send_on": true, "udp_bind": true,
	"udp_recv": true, "udp_last_error": true,
	"ws_accept": true, "ws_send_text": true, "ws_recv_text": true,
	"ws_last_error": true,
}

// nativeCapabilityRefusal reports why a KNOWN builtin cannot be lowered on the
// native target, or nil when the name is not a known-unsupported builtin.
//
// Phase 152-A: sockets are a deliberate capability boundary, not a gap and not a
// work-in-progress. The program is rejected BY NAME at check time rather than
// emitting a call to a label that does not exist. That distinction matters: the
// generic "undefined function" message a missing ftab entry produces cannot tell
// "this target has no sockets" from "this program is invalid", so a caller
// cannot act on it. The C23 path is untouched and keeps the full std.net surface.
//
// The stdlib wrappers (net_dial, net_serve, ...) are ordinary Karkain functions
// once the module is assembled, so the refusal fires on the builtin inside their
// bodies -- which names the actual missing primitive.
func nativeCapabilityRefusal(name string) error {
	// v1.2.28: the native target has no GUI/windowing backend (its syscalls
	// are limited to write and exit). The C23 path keeps the std.gui surface.
	if name == "gui_available" {
		return fmt.Errorf("error[K145]: '%s' is not available on the native target (the native runtime has no windowing backend). The C23 path keeps the std.gui capability surface -- build with --target c23", name)
	}
	if nativeSocketBuiltins[name] {
		return fmt.Errorf("error[K145]: '%s' is not available on the native target (the native runtime has no socket syscalls; only write and exit exist). The C23 path keeps the full std.net surface -- build with --target c23", name)
	}
	return nil
}

// retKindOf infers the value kind a function returns: every `return` in
// its body (descending into control flow) must agree; no returns means
// int (the missing-return-yields-0 rule). Cyclic call graphs that never
// ground out are a loud K145.
func (b *Builder) retKindOf(name string) (int, error) {
	if k, done := b.retKind[name]; done {
		return k, nil
	}
	return b.retKindVisit(name, map[string]bool{})
}

func (b *Builder) retKindVisit(name string, visiting map[string]bool) (int, error) {
	if k, done := b.retKind[name]; done {
		return k, nil
	}
	if visiting[name] {
		return KindInt, fmt.Errorf("error[K145]: cannot determine return kind of recursive function '%s'", name)
	}
	fd, ok := b.ftab[name]
	if !ok {
		// Phase 152-A: name a known-but-unsupported builtin for what it is
		// before falling back to the generic undefined-function diagnostic.
		// This is checked during KIND INFERENCE, which is why a std.net
		// program meets the socket boundary before any emission limit.
		if err := nativeCapabilityRefusal(name); err != nil {
			return KindInt, err
		}
		return KindInt, fmt.Errorf("error[K145]: undefined function '%s'", name)
	}
	visiting[name] = true
	// Local varDecl map for resolving returned identifiers, seeded with
	// the parameter kinds (untyped parameters are ints).
	vars := map[string]parser.Node{}
	pstr := map[string]int{}
	for i, p := range fd.Params {
		pstr[p] = b.paramKind(fd, i)
	}
	// Phase 150B3b: a returned record needs its TYPE, not just "some record",
	// because a call site has to know the layout to read a field through the
	// returned value. Record parameters contribute their annotated type and a
	// `return <record param>` forwards it unchanged.
	rsn := map[string]string{}
	for _, p := range fd.Params {
		if t := b.structParam[fd.Name+"."+p]; t != "" {
			rsn[p] = t
		}
	}
	var collectVars func(stmts []parser.Node)
	collectVars = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch n := s.(type) {
			case *parser.VarDeclStmt:
				vars[n.Name] = n.Value
				// Phase 150B3b: a local bound to a struct literal carries
				// that type, so `return p` and `p.x` both resolve it.
				if lit, ok := n.Value.(*parser.StructLiteral); ok {
					if _, known := b.structs[lit.TypeName]; known {
						rsn[n.Name] = lit.TypeName
					}
				}
			case *parser.IfStmt:
				collectVars(n.Consequence)
				collectVars(n.Alternative)
			case *parser.WhileStmt:
				collectVars(n.Body)
			case *parser.ForStmt:
				collectVars(n.Body)
			case *parser.ForInStmt:
				collectVars(n.Body)
			case *parser.BlockStmt:
				collectVars(n.Statements)
			}
		}
	}
	collectVars(fd.Body)
	seen := false
	kind := KindInt
	// Phase 150B3b: the struct type this function returns ("" for none).
	retType := ""
	var walkReturns func(stmts []parser.Node) error
	walkReturns = func(stmts []parser.Node) error {
		for _, s := range stmts {
			switch n := s.(type) {
			case *parser.ReturnStmt:
				if n.Value == nil {
					continue
				}
				k, err := b.retKindOfExpr(n.Value, vars, pstr, rsn, visiting)
				if err != nil {
					return err
				}
				if !seen {
					seen, kind = true, k
					if k == KindStruct {
						retType = b.structTypeOfRet(name, n.Value, rsn)
					}
				} else if kind != k {
					return fmt.Errorf("error[K145]: function '%s' mixes %s and %s returns", name, kindName(kind), kindName(k))
				} else if k == KindStruct {
					// Two record returns of DIFFERENT types would make the
					// caller's field read ambiguous, so the disagreement is
					// an error rather than a silent first-wins.
					t := b.structTypeOfRet(name, n.Value, rsn)
					if t != retType {
						return fmt.Errorf("error[K145]: function '%s' returns both '%s' and '%s' records", name, retType, t)
					}
				}
			case *parser.IfStmt:
				if err := walkReturns(n.Consequence); err != nil {
					return err
				}
				if err := walkReturns(n.Alternative); err != nil {
					return err
				}
			case *parser.WhileStmt:
				if err := walkReturns(n.Body); err != nil {
					return err
				}
			case *parser.ForStmt:
				if err := walkReturns(n.Body); err != nil {
					return err
				}
			case *parser.ForInStmt:
				if err := walkReturns(n.Body); err != nil {
					return err
				}
			case *parser.BlockStmt:
				if err := walkReturns(n.Statements); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walkReturns(fd.Body); err != nil {
		return KindInt, err
	}
	delete(visiting, name)
	b.retKind[name] = kind
	// Phase 150B3b: publish the record type so a call site can read a field
	// through the returned value. Recorded only for a genuine record return;
	// every other function leaves the entry absent.
	if kind == KindStruct {
		if retType == "" {
			return KindInt, fmt.Errorf("error[K145]: cannot determine the record type returned by '%s' (annotate the record parameter, or return a struct literal)", name)
		}
		b.retStruct[name] = retType
	}
	return kind, nil
}

// structTypeOfRet resolves the declared struct type of a returned record
// expression: a struct literal names its own type, and an identifier carries
// the type recorded for a record parameter or a literal-bound local.
func (b *Builder) structTypeOfRet(fname string, n parser.Node, rsn map[string]string) string {
	switch x := n.(type) {
	case *parser.StructLiteral:
		if _, ok := b.structs[x.TypeName]; ok {
			return x.TypeName
		}
	case *parser.Identifier:
		return rsn[x.Name]
	case *parser.CallExpr:
		return b.retStruct[x.Function]
	}
	return ""
}

// retKindOfExpr classifies a returned value expression.
//
// rsn maps a name to the record type it holds, so a `return p` of a record
// parameter or a literal-bound local classifies as a record (and the caller
// learns its concrete type from structTypeOfRet).
func (b *Builder) retKindOfExpr(n parser.Node, vars map[string]parser.Node, pstr map[string]int, rsn map[string]string, visiting map[string]bool) (int, error) {
	switch x := n.(type) {
	case *parser.StringLiteral:
		return KindString, nil
	case *parser.IntLiteral:
		return KindInt, nil
	case *parser.BoolLiteral:
		return KindInt, nil
	case *parser.Float64Literal:
		return KindFloat, nil
	case *parser.AtomicOp:
		return KindInt, nil
	case *parser.StructLiteral:
		if _, ok := b.structs[x.TypeName]; ok {
			return KindStruct, nil
		}
		return KindInt, fmt.Errorf("error[K145]: unknown struct type '%s' in return", x.TypeName)
	case *parser.DotExpr:
		// A field read has the FIELD's kind, never the record's.
		if id, ok := x.Left.(*parser.Identifier); ok {
			if t := rsn[id.Name]; t != "" {
				si := b.structs[t]
				if _, kind, ok := si.structField(x.Right); ok {
					return kind, nil
				}
				return KindInt, fmt.Errorf("error[K145]: unknown field '%s' in struct '%s'", x.Right, t)
			}
		}
		return KindInt, fmt.Errorf("error[K145]: unsupported record field access in return (%T)", n)
	case *parser.Identifier:
		if k, isParam := pstr[x.Name]; isParam {
			return k, nil
		}
		if t := rsn[x.Name]; t != "" {
			return KindStruct, nil
		}
		v, ok := vars[x.Name]
		if !ok {
			return KindInt, fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
		}
		if v == nil {
			return KindInt, nil
		}
		return b.retKindOfExpr(v, vars, pstr, rsn, visiting)
	case *parser.BinaryExpr:
		// Phase 150A: arithmetic inherits float when either operand is
		// float, exactly like exprKind. Returning KindInt here would let a
		// float-valued expression be inferred as an int return while the
		// body leaves f64 bits in RAX ΓÇö a silent type confusion, so the
		// classification must agree with emission.
		// Phase 150B: `a + b` over two STRINGS is concatenation and yields
		// a string, exactly as it does in emitStr. Without this the function
		// is inferred as an int return, the call site classifies the call as
		// KindInt, and print(join()) takes the print_int path with the
		// string's POINTER in RAX -- printing a heap address as a decimal
		// instead of the text. Same class of bug as the float case below,
		// which is why both operand kinds are classified before choosing.
		lk, err := b.retKindOfExpr(x.Left, vars, pstr, rsn, visiting)
		if err != nil {
			return KindInt, err
		}
		rk, err := b.retKindOfExpr(x.Right, vars, pstr, rsn, visiting)
		if err != nil {
			return KindInt, err
		}
		if lk == KindString && rk == KindString {
			// Only `+` concatenates; any other operator over two strings is
			// a loud refusal at emission (emitStr), so it is not a string
			// result here either.
			if x.Operator != "+" {
				return KindInt, fmt.Errorf("error[K145]: unsupported string operator '%s' (only + concatenates)", x.Operator)
			}
			return KindString, nil
		}
		switch x.Operator {
		case "+", "-", "*", "/", "%":
			// Phase 150A: arithmetic inherits float when either operand is
			// float, exactly like exprKind. Returning KindInt here would let a
			// float-valued expression be inferred as an int return while the
			// body leaves f64 bits in RAX ΓÇö a silent type confusion, so the
			// classification must agree with emission.
			if lk == KindFloat || rk == KindFloat {
				return KindFloat, nil
			}
			return KindInt, nil
		default:
			// A comparison yields an int on both engines.
			return KindInt, nil
		}
	case *parser.UnaryExpr:
		return b.retKindOfExpr(x.Operand, vars, pstr, rsn, visiting)
	case *parser.ArrayLiteral:
		return KindArray, nil
	case *parser.MapLiteral:
		return KindMap, nil
	case *parser.IndexExpr:
		// A string index yields a one-byte string; an array index yields an
		// int element. The parameter-kind map pstr tells the two apart.
		if id, ok := x.Left.(*parser.Identifier); ok {
			if k, isParam := pstr[id.Name]; isParam && k == KindString {
				return KindString, nil
			}
			if b.kinds[id.Name] == KindStringArray {
				return KindString, nil
			}
		}
		return KindInt, nil
	case *parser.CallExpr:
		// Phase 152-B1: the string builtins return a string, and they are not
		// user functions, so they must not fall through to retKindVisit
		// (which reports "undefined function" for a name with no ftab entry).
		if x.Module == "" && !x.IsCFunc {
			switch x.Function {
			case "trim", "hex_decode_bytes", "hex_encode_bytes", "base64_encode_bytes", "base64_decode_bytes", "sha256_hex":
				return KindString, nil
			case "len", "int", "contains", "hasKey", "utf8_valid_bytes":
				return KindInt, nil
			case "str", "substr", "sha512_hex":
				return KindString, nil
			case "split", "str_split":
				return KindStringArray, nil
			case "map_keys_of":
				return KindArray, nil
			}
		}
		return b.retKindVisit(x.Function, visiting)
	default:
		return KindInt, fmt.Errorf("error[K145]: unsupported return expression %T", n)
	}
}

func (b *Builder) internRodata(s string) uint64 {
	if off, ok := b.strs[s]; ok {
		return off
	}
	off := uint64(len(b.rodata))
	b.rodata = append(b.rodata, s...)
	b.strs[s] = off
	return off
}

func (b *Builder) rodataRef(r Reg, s string) {
	b.patches = append(b.patches, addrPatch{pos: b.e.imm64Patch(r), roOff: b.internRodata(s)})
}

// emitWrite emits the payload write for (RDI=fd, RSI=ptr, RDX=len):
// a raw syscall on Linux/macOS (numbers via sysWrite), the kernel32
// WriteFile sequence on Windows (Phase 149).
func (b *Builder) emitWrite() {
	if b.goos == OSWindows {
		b.emitWinWrite()
		return
	}
	b.e.MovRegImm32(RAX, b.sysWrite())
	b.e.Syscall()
	// NOTE: keep this body as raw emitter calls ΓÇö the 148C replaceAll
	// that introduced emitWrite once rewrote this branch into infinite
	// self-recursion. Do not route through emitWrite here.
}

// emitWinWrite emits write(1, RSI, RDX) through kernel32 WriteFile.
// Win64 passes the first four args in RCX,RDX,R8,R9 with a 32-byte
// caller shadow; kernel calls preserve RBX/RBP/RDI/RSI/R12-R15
// (callee-saved) but may clobber everything else ΓÇö including RCX/RDX
// on return ΓÇö so ptr/len ride the stack across the GetStdHandle call
// and registers reload after it. print_float issues several small
// writes back-to-back (sign, int part, ".", fraction, newline), so
// preserving RSI across this boundary is load-bearing: without it the
// second write reuses a clobbered pointer and prints garbage.
func (b *Builder) emitWinWrite() {
	// Phase 150C fix. The push order here was RSI, RDX, RBX while the
	// pops below were RDX, RSI, ... RBX -- so every pop read the wrong
	// slot: `pop rdx` returned RBX's value and `pop rsi` returned RDX's.
	// WriteFile then received a garbage buffer pointer and a garbage
	// length, wrote nothing, and returned without an error, so the
	// process exited 0 with EMPTY stdout. RBX is pushed FIRST (deepest)
	// because its pop happens LAST: it has to survive both kernel32
	// calls, and print_float keeps an end pointer in RBX across writes.
	//
	// This went unnoticed because the PE execution tests guard on
	// `if out != ""`, which treats empty output as "did not run" and
	// skips the comparison -- exactly the symptom this bug produces.
	b.e.PushReg(RBX)
	b.e.PushReg(RSI)
	b.e.PushReg(RDX)
	// 32 = the Win64 caller shadow for GetStdHandle. With three live
	// pushes (24 bytes) above it, rsp%16 lands on 0 before the call,
	// which is what Win64 requires.
	b.e.SubRsp(32)
	b.e.MovRegImm32(RCX, stdOutHandle) // STD_OUTPUT_HANDLE
	b.iatCall(IATGetStdHandle)
	b.e.AddRsp(32)
	b.e.PopReg(RDX)
	b.e.PopReg(RSI)
	b.e.MovRegReg(RCX, RAX)
	b.e.MovRegReg(R8, RDX)
	b.e.MovRegReg(RDX, RSI)
	// 48 = 32 shadow + 8 written-dword + 8 pad. RBX is still live on the
	// stack here (8 bytes), so the caller's rsp already sits 8 lower than
	// the pre-push baseline; 48 keeps rsp%16 == 0 at the call, where 40
	// would flip it to 8 and fault inside kernel32.
	b.e.SubRsp(48)
	b.e.LeaRegStack(R9, 24)
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, 32)
	b.iatCall(IATWriteFile)
	b.e.AddRsp(48)
	// Win64 WriteFile may clobber RCX/RDX (and R8-R11) on return, so
	// restore the caller's RBX after the shadow is released.
	b.e.PopReg(RBX)
}

// emitWriteStderr emits (RDI=fd, RSI=ptr, RDX=len) to the standard error
// stream.
//
// Phase 152-B0: emitWrite honours the fd only where the fd is real -- the
// Linux/macOS raw write syscall takes it in RDI. The Windows path resolved
// GetStdHandle(STD_OUTPUT_HANDLE) unconditionally, so on PE "write to fd 2"
// silently went to STDOUT. A runtime-error diagnostic written to the wrong
// stream is not the Phase-100 contract, so the handle is parameterised here:
// the syscall path sets RDI to the fd, and the Windows path is given the
// matching STD_* handle. emitWrite itself is unchanged.
func (b *Builder) emitWriteStderr() {
	if b.goos == OSWindows {
		b.emitWinWriteHandle(stdErrHandle)
		return
	}
	b.e.MovRegImm32(RDI, 2)
	b.e.MovRegImm32(RAX, b.sysWrite())
	b.e.Syscall()
}

// emitWinWriteHandle is emitWrite's Windows body with the std handle chosen by
// the caller instead of hardcoded to stdout. Split out of emitWinWrite so the
// stdout path keeps its exact byte sequence.
func (b *Builder) emitWinWriteHandle(handle uint32) {
	b.e.PushReg(RBX)
	b.e.PushReg(RSI)
	b.e.PushReg(RDX)
	b.e.SubRsp(32)
	b.e.MovRegImm32(RCX, stdErrHandle)
	b.iatCall(IATGetStdHandle)
	b.e.AddRsp(32)
	b.e.PopReg(RDX)
	b.e.PopReg(RSI)
	b.e.MovRegReg(RCX, RAX)
	b.e.MovRegReg(R8, RDX)
	b.e.MovRegReg(RDX, RSI)
	b.e.SubRsp(48)
	b.e.LeaRegStack(R9, 24)
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, 32)
	b.iatCall(IATWriteFile)
	b.e.AddRsp(48)
	b.e.PopReg(RBX)
}

// emitWindowsExit emits the _start tail on Windows: ExitProcess(main's
// value). Win64 requires caller shadow even for a single argument
// (entry alignment itself is fixed by AndRspNeg16 before the main call).
func (b *Builder) emitWindowsExit() {
	b.e.MovRegReg(RCX, RAX)
	b.e.SubRsp(32)
	b.iatCall(IATExitProcess)
}

// emitExitWithCode terminates the process with an explicit code, on either
// container. Phase 152-B0: the Phase-100 runtime-error contract ends in
// exit(1), and the only exit the native target had was the _start tail
// (ExitProcess on PE, the exit syscall elsewhere) which runs once, after main
// returns. A runtime error must terminate from inside a function body, so the
// same two mechanisms are reused here as a callable sequence.
//
// It does not return: both paths end the process.
func (b *Builder) emitExitWithCode(code int32) {
	if b.goos == OSWindows {
		b.e.MovRegImm32(RCX, uint32(code))
		b.e.SubRsp(32)
		b.iatCall(IATExitProcess)
		return
	}
	b.e.MovRegImm32(RDI, uint32(code))
	b.e.MovRegImm32(RAX, b.sysExit())
	b.e.Syscall()
}

// emitWinBootstrap emits the loader-independent kernel32 bootstrap
// (Phase 149): the host loader maps the image and runs entry but does
// not snap the IAT on minimal images (proven: slots keep file content
// at runtime), so _start resolves ExitProcess/GetStdHandle/WriteFile
// itself via the PEB and publishes the addresses into the IAT slots
// (writable .idata) before main runs. Standard shellcode technique,
// fully deterministic: PEB (gs:[0x60]) -> Ldr -> module walk matching
// "kernel32.dll" (never positional) -> export table walk per name.
// Clobbers RAX,RCX,RDX,RSI,RDI,RBP,R8-R11 (nothing is live pre-main);
// RSP is never moved. A missing module or export hits Int3: loud,
// never silent wrong-code.
func (b *Builder) emitWinBootstrap() {
	b.e.MovRegGsMem(RAX, 0x60)      // PEB
	b.e.LoadBaseOff(RAX, RAX, 0x18) // PEB->Ldr
	b.e.LoadBaseOff(RAX, RAX, 0x20) // InMemoryOrder head
	b.e.MovRegImm32(R11, 64)        // walk bound (every process has kernel32)
	walkLbl := b.fresh("k32walk")
	nextLbl := b.fresh("k32next")
	foundLbl := b.fresh("k32found")
	failLbl := b.fresh("k32fail")
	b.e.Mark(walkLbl)
	b.e.LoadBaseOff(RAX, RAX, 0) // Flink -> entry links
	b.e.MovRegReg(RBX, RAX)
	b.e.SubRegImm32(RBX, 0x10) // links field -> entry base
	// Phase-149 correction: 64-bit LDR_DATA_TABLE_ENTRY puts DllBase at
	// +0x30 and BaseDllName at +0x58 (Length +0, Buffer +8); +0x28/+0x50
	// is the 32-bit shape and skipped every module into the Int3.
	b.e.MovzxRegMem16(RCX, RBX, 0x58)
	b.e.CmpRegImm32(RCX, 24) // "kernel32.dll" is 24 bytes
	b.e.Jnz(nextLbl)
	b.e.LoadBaseOff(RDX, RBX, 0x60) // BaseDllName.Buffer
	// Phase-149 ground truth: BaseDllName arrives UPPERCASE
	// (KERNEL32.DLL ΓÇö read live from the PEB), so fold each WCHAR
	// with 0x20 before comparing against lowercase (folding is a
	// no-op for the digits and dots in this alphabet).
	for k, ch := range "kernel32.dll" {
		b.e.MovzxRegMem16(R8, RDX, k*2)
		b.e.OrRegImm8(R8, 0x20)
		b.e.CmpRegImm32(R8, uint32(ch))
		b.e.Jnz(nextLbl)
	}
	b.e.LoadBaseOff(R10, RBX, 0x30) // DllBase -> kept for all resolves
	b.e.Jmp(foundLbl)
	b.e.Mark(nextLbl)
	b.e.DecReg(R11)
	b.e.Jnz(walkLbl)
	b.e.Mark(failLbl)
	b.e.Int3()
	b.e.Mark(foundLbl)
	b.emitWinResolve("ExitProcess", IATExitProcess)
	b.emitWinResolve("GetStdHandle", IATGetStdHandle)
	b.emitWinResolve("WriteFile", IATWriteFile)
}

// emitWinResolve emits one export-table walk resolving a kernel32 name
// (R10 holds the module base): names/ordinals/functions pointers,
// count-bounded candidate loop with unrolled byte compares, resolved
// address published to the IAT slot. Falls into Int3 when exhausted.
func (b *Builder) emitWinResolve(name string, slot int) {
	b.e.LoadBaseOff32(RCX, R10, 0x3C) // e_lfanew
	b.e.MovRegReg(RDX, R10)
	b.e.AddRegReg(RDX, RCX) // RDX = NT headers
	// Phase-149 ground truth: the export directory is at NT+136
	// (COFF 24 + Optional 112 ΓÇö the +96 shape is the 32-bit header;
	// verified live against kernel32: dir[0] VA 0xA65F0). The old +120
	// read garbage and faulted the first namesPtr load.
	b.e.LoadBaseOff32(RCX, RDX, 136) // export directory RVA
	b.e.MovRegReg(RDX, R10)
	b.e.AddRegReg(RDX, RCX)         // RDX = export directory
	b.e.LoadBaseOff32(R9, RDX, 24)  // NumberOfNames
	b.e.LoadBaseOff32(RCX, RDX, 32) // AddressOfNames
	b.e.MovRegReg(RSI, R10)
	b.e.AddRegReg(RSI, RCX)         // RSI = namesPtr
	b.e.LoadBaseOff32(RCX, RDX, 36) // AddressOfNameOrdinals
	b.e.MovRegReg(RDI, R10)
	b.e.AddRegReg(RDI, RCX)         // RDI = ordPtr
	b.e.LoadBaseOff32(RCX, RDX, 28) // AddressOfFunctions
	b.e.MovRegReg(RBP, R10)
	b.e.AddRegReg(RBP, RCX) // RBP = funcsPtr
	loopLbl := b.fresh("exprt")
	nextLbl := b.fresh("expnext")
	doneLbl := b.fresh("expdone")
	failLbl := b.fresh("expfail")
	b.e.Mark(loopLbl)
	b.e.TestRegReg(R9, R9)
	b.e.Jz(failLbl)
	b.e.LoadBaseOff32(RCX, RSI, 0) // nameRVA
	b.e.MovRegReg(RDX, R10)
	b.e.AddRegReg(RDX, RCX) // RDX = candidate name
	// Export names are ASCII bytes; compare them as aligned pairs
	// (odd tail pairs against the NUL terminator, always mapped).
	for k := 0; k < len(name); k += 2 {
		lo := uint32(name[k])
		var hi uint32
		if k+1 < len(name) {
			hi = uint32(name[k+1])
		}
		b.e.MovzxRegMem16(R8, RDX, k)
		b.e.CmpRegImm32(R8, lo|hi<<8)
		b.e.Jnz(nextLbl)
	}
	b.e.MovzxRegMem16(R8, RDI, 0) // ordinal
	b.e.LoadScaled32(RAX, RBP, R8, 4, 0)
	b.e.MovRegReg(RDX, R10)
	b.e.AddRegReg(RDX, RAX)
	// Phase-149 correction: 48 A3 stores RAX specifically (moffs form
	// is accumulator-only), so the resolved address moves RDX -> RAX
	// first ΓÇö storing RDX's predecessor (the raw funcRVA) was silently
	// publishing garbage into the slot.
	b.e.MovRegReg(RAX, RDX)
	pos := b.e.StoreAbs64Placeholder()
	b.apatches = append(b.apatches, absPatch{pos: pos, index: slot})
	b.e.Jmp(doneLbl)
	b.e.Mark(nextLbl)
	b.e.AddRegImm32(RSI, 4)
	b.e.AddRegImm32(RDI, 2)
	b.e.DecReg(R9)
	b.e.Jmp(loopLbl)
	b.e.Mark(failLbl)
	b.e.Int3()
	b.e.Mark(doneLbl)
}

// iatCall emits movabs rax, <IAT slot index> + call rax for a kernel32
// import (Phase 149, PE target only). The slot address resolves at link
// time against the .idata base, reusing the imm64 placeholder machinery.
func (b *Builder) iatCall(index int) {
	pos := b.e.imm64Patch(RAX)
	b.ipatches = append(b.ipatches, iatPatch{pos: pos, index: index})
	b.e.CallReg(RAX)
}

func (b *Builder) emitHelpers() {
	b.e.Mark("print_int")
	b.e.SubRsp(64)
	b.e.MovRegReg(RAX, RDI)
	b.e.MovRegReg(RSI, RSP)
	b.e.AddRegImm32(RSI, 64)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jns("print_int_pos")
	b.e.NegReg(RAX)
	b.e.PushReg(RAX)
	b.e.PushReg(RSI)
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.rodataRef(RSI, "-")
	// Phase 150C: the sign write must go through emitWrite, not a raw
	// Syscall. A raw `syscall` is the Linux/macOS write(1, ptr, 1), but on
	// the Windows container the instruction has no valid meaning: the "-"
	// was silently never written, so every negative integer printed as its
	// absolute value (print(-1) printed "1", 3-10 printed "7") while the
	// positive path -- which already used emitWrite -- was correct. The
	// ELF goldens could not see it, which is why this only ever appeared
	// once the PE execution guard stopped skipping empty output.
	//
	// RSI (the digit buffer pointer) and RAX (the magnitude) are pushed
	// across the call, because emitWrite/Win64 clobbers volatile registers;
	// the pops below restore them for the digit loop.
	b.emitWrite()
	b.e.PopReg(RSI)
	b.e.PopReg(RAX)
	b.e.Mark("print_int_pos")
	b.e.MovRegImm32(RCX, 10)
	b.e.Mark("print_int_loop")
	b.e.Cqo()
	b.e.DivReg(RCX)
	b.e.AddRegImm32(RDX, '0')
	b.e.DecReg(RSI)
	b.e.StoreMem8(RSI, RDX)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jnz("print_int_loop")
	b.e.MovRegReg(RBX, RSP)
	b.e.AddRegImm32(RBX, 64)
	b.e.MovRegReg(RDX, RBX)
	b.e.SubRegReg(RDX, RSI)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.AddRsp(64)
	// Phase 147: `print` terminates the line (matches the C-backend
	// contract the execution goldens pin: "42\n", not "42"). RDI is
	// still 1 from the payload write; syscalls clobber only RCX/R11.
	b.printNewline()
	b.e.Ret()

	b.e.Mark("print_str")
	b.e.MovRegReg(RDX, RSI)
	b.e.MovRegReg(RSI, RDI)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.printNewline()
	b.e.Ret()

	// print_float: exact %g-compatible formatter for binary64.
	// Input: RDI = f64 bit pattern. Output: decimal text + '\n' to stdout.
	// Scratch: 20 ├ù 8-byte limb array at [RSP+FRAME_LIMBS], digit buffer
	// at [RSP+FRAME_DIGITS], plus a few scalar slots.
	// Algorithm: exact binary64 decomposition ΓåÆ 20-limb big-int (limb[i]
	// is u64, base 2^64) ΓåÆ repeated multiply by 10 with full-limb
	// carry ΓåÆ extract 7th digit + sticky for round-half-even ΓåÆ format
	// per %g (fixed if -4 Γëñ X < 6 else scientific) ΓåÆ trim trailing
	// zeros ΓåÆ write via emitWrite.
	//
	// Phase 150A: emitted only when the program can produce a float at all
	// (scanFloatUsage). print_float is the sole consumer of that state, and
	// gating it is what keeps int/string-only images byte-identical to
	// increment 149 (the ELF byte-identity differential pins that).
	if b.usesFloat {
		b.emitPrintFloatHelper()
	}

	// Phase 150B: the bump allocator, emitted only when the program
	// allocates (heapSize > 0). Same gating rationale as print_float.
	if b.heapSize > 0 {
		b.emitAllocHelper()
	}

	// Phase 150B3c: the map runtime, emitted only when the program uses a
	// map. The helpers call alloc, so they must come after it in the text
	// (a forward call would patch to a label that does not exist yet).
	if b.usesMap {
		b.emitMapHelpers()
	}

	// Phase 152-B0: the runtime-error reporter, emitted only when the program
	// contains an operation that can raise. Same gating rationale as
	// print_float and alloc: an unused reporter costs bytes, never
	// correctness, and keeping it out is what preserves the increment-149
	// byte-identity pins for every program that cannot fail.
	if b.usesRuntimeError {
		b.emitRuntimeErrorHelper()
	}
	// Phase 152-B1: the string codecs. trim allocates nothing (it is a view),
	// so it is emitted independently of the arena; the three byte-transforming
	// codecs need alloc, so the arena must exist first -- exactly the ordering
	// constraint emitMapHelpers already documents.
	if b.usesTrim {
		b.emitTrimHelper()
	}
	// The byte-transforming codecs allocate, so they must come after the
	// arena; emitHexDecodeHelper calls both `alloc` and the runtime-error
	// reporter. Each is gated on its own pre-pass flag so a program that uses
	// only trim still carries neither. The reporter is guaranteed present
	// whenever usesHexDecode is set -- the same pre-pass ORs the decoding
	// codecs into usesRuntimeError -- so no second guard is needed here.
	if b.usesHexDecode {
		b.emitHexDecodeHelper()
	}
	if b.usesBase64Encode {
		b.emitBase64EncodeHelper()
	}
	if b.usesBase64Decode {
		b.emitBase64DecodeHelper()
	}
	// Phase 152-B2: sha256_hex allocates and calls alloc, so it is emitted
	// after the arena for the same reason the three codecs above are.
	if b.usesSHA256 {
		b.emitSHA256Helper()
	}
}

// sha256CallSites counts the sha256_hex call sites in a program. It exists
// because the arena bound for that builtin is a FIXED per-site cost (65 bytes)
// rather than a function of the input length, so it cannot be folded into the
// proportional codecArenaBytes formula.
//
// The walk is deliberately the same shape as scanStringCodecs so a site this
// misses is a site whose allocator bound is missing too -- both would be wrong
// together rather than independently.
func sha256CallSites(prog *parser.Program) int {
	n := 0
	var walkExpr func(node parser.Node)
	walkExpr = func(node parser.Node) {
		if node == nil {
			return
		}
		if c, ok := node.(*parser.CallExpr); ok && c.Module == "" && !c.IsCFunc && c.Function == "sha256_hex" {
			n++
		}
		switch x := node.(type) {
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.SliceExpr:
			walkExpr(x.Target)
			walkExpr(x.Start)
			walkExpr(x.End)
		case *parser.DotExpr:
			walkExpr(x.Left)
		case *parser.ArrayLiteral:
			for _, el := range x.Elements {
				walkExpr(el)
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body)
			case *parser.VarDeclStmt:
				walkExpr(x.Value)
			case *parser.PrintStmt:
				walkExpr(x.Value)
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.ReturnStmt:
				walkExpr(x.Value)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			default:
				walkExpr(s)
			}
		}
	}
	walkStmts(prog.Statements)
	return n
}

// scanStringCodecs reports which of the Phase-152-B1 string builtins the program
// calls, how many call sites there are, and the largest literal length reachable
// at any of them.
//
// Phase 152-B1. The four builtins are ordinary call sites in the assembled
// program, so the stdlib wrappers (`str_trim` -> `trim`, `hex_decode` ->
// `hex_decode_bytes`, ...) reach the native backend as plain calls to these names.
// They are the ONLY names handled: `split` is deliberately absent because its
// `string[]` result has no native representation yet.
func scanStringCodecs(prog *parser.Program) (trim, hexDec, b64Enc, b64Dec, sha bool, sites, maxLit int) {
	var totalLit int
	isCodec := func(n parser.Node) (string, bool) {
		c, ok := n.(*parser.CallExpr)
		if !ok || c.Module != "" || c.IsCFunc {
			return "", false
		}
		switch c.Function {
		case "trim":
			return "trim", true
		case "hex_decode_bytes":
			return "hex_decode_bytes", true
		case "base64_encode_bytes":
			return "base64_encode_bytes", true
		case "base64_decode_bytes":
			return "base64_decode_bytes", true
		case "sha256_hex":
			return "sha256_hex", true
		}
		return "", false
	}
	// litLen is the largest string LITERAL reachable as an argument, using the
	// same closure argument as the concat bound: an input cannot exceed the
	// program's total literal bytes. Concatenations of literals are measured as
	// the sum of their operands' literal bytes.
	var litLen func(n parser.Node) int
	litLen = func(n parser.Node) int {
		switch x := n.(type) {
		case *parser.StringLiteral:
			return len(x.Value)
		case *parser.BinaryExpr:
			if x.Operator == "+" {
				return litLen(x.Left) + litLen(x.Right)
			}
		}
		return 0
	}
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil {
			return
		}
		// Every string value in a program derives from literals, so the total
		// literal bytes is an upper bound on what ANY codec can be handed. It is
		// tracked here and used to widen maxIn below, because the literal-size
		// measurement above only sees a literal written AT the call site: a
		// codec applied to a variable (`let s = "..."; f(s)`) measured zero,
		// sized the arena for nothing, and the allocator trapped at run time.
		if lit, ok := n.(*parser.StringLiteral); ok {
			totalLit += len(lit.Value)
		}
		if name, ok := isCodec(n); ok {
			sites++
			c := n.(*parser.CallExpr)
			// The arity is validated later, in checkStringCodecArgs, which
			// produces the K145 refusal a malformed program should get.
			// This pre-pass runs FIRST, so it must not index Args[0]
			// unconditionally: `sha256_hex()` with no arguments panicked
			// here (index out of range) before that refusal could run. A
			// compiler must not crash on a program it is about to reject
			// with a diagnostic, so a wrong-arity call contributes a site
			// and no literal measurement.
			if len(c.Args) > 0 {
				if l := litLen(c.Args[0]); l > maxLit {
					maxLit = l
				}
			}
			switch name {
			case "trim":
				trim = true
			case "hex_decode_bytes":
				hexDec = true
			case "base64_encode_bytes":
				b64Enc = true
			case "base64_decode_bytes":
				b64Dec = true
			case "sha256_hex":
				sha = true
			}
		}
		switch x := n.(type) {
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.SliceExpr:
			walkExpr(x.Target)
			walkExpr(x.Start)
			walkExpr(x.End)
		case *parser.DotExpr:
			walkExpr(x.Left)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body)
			case *parser.VarDeclStmt:
				walkExpr(x.Value)
			case *parser.PrintStmt:
				walkExpr(x.Value)
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.ReturnStmt:
				walkExpr(x.Value)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			case *parser.MatchExpr:
				walkExpr(x.Value)
				for _, arm := range x.Arms {
					walkExpr(arm.Body)
					walkExpr(arm.Pattern.Value)
				}
			default:
				walkExpr(s)
			}
		}
	}
	walkStmts(prog.Statements)
	// The arena bound must hold for a codec whose argument is a variable, not
	// just one written inline, so widen the measured maximum to the program's
	// total literal bytes. Over-estimating is safe here: the arena only has to
	// be large enough, and its exhaustion trap must stay unreachable for a
	// program that compiles.
	if totalLit > maxLit {
		maxLit = totalLit
	}
	return trim, hexDec, b64Enc, b64Dec, sha, sites, maxLit
}

// scanRuntimeErrorUsage reports whether the program contains an operation that
// can raise a Phase-100 runtime error, gating the reporter helper.
//
// Phase 152-B0. The test is an over-approximation on purpose: ANY index
// expression counts. The pre-pass runs before type inference, so it cannot know
// whether the target is an array, a string or a map, and narrowing it would
// need the same kind pass the value model only builds during layout. Over-
// approximating is the safe direction here and matches how this file already
// treats the float formatter ("an unused formatter costs bytes, never
// correctness"), while a MISSING reporter would fail at link time on a call to
// a label that was never emitted.
//
// The 152-B0 raising site is the array-index bounds check. Division and the
// string-slice bounds are deliberately NOT included: C23's karkain_slice clamps
// slice bounds instead of raising, so a native slice diagnostic would have no
// reference text to match (see docs/audit/PHASE-152-BASELINE.md).
func scanRuntimeErrorUsage(prog *parser.Program) bool {
	found := false
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil || found {
			return
		}
		switch x := n.(type) {
		case *parser.IndexExpr:
			found = true
			return
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.CallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.DotExpr:
			walkExpr(x.Left)
		case *parser.SliceExpr:
			walkExpr(x.Target)
			walkExpr(x.Start)
			walkExpr(x.End)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		case *parser.VarDeclStmt:
			walkExpr(x.Value)
		case *parser.PrintStmt:
			walkExpr(x.Value)
		case *parser.ExprStmt:
			walkExpr(x.Expression)
		case *parser.ReturnStmt:
			walkExpr(x.Value)
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.FuncDecl:
				walkStmts(x.Body)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			case *parser.MatchExpr:
				walkExpr(x.Value)
				for _, arm := range x.Arms {
					walkExpr(arm.Body)
					walkExpr(arm.Pattern.Value)
				}
			default:
				walkExpr(s)
			}
		}
	}
	walkStmts(prog.Statements)
	return found
}

// checkStringCodecArgs validates the single string receiver of a Phase-152-B1
// string builtin. A wrong arity or a non-string argument is a loud K145 rather
// than a silent read of the wrong pair, matching how checkLenArgs and
// checkPushArgs behave.
func (b *Builder) checkStringCodecArgs(x *parser.CallExpr) error {
	if len(x.Args) != 1 {
		return fmt.Errorf("error[K145]: %s() takes 1 argument (got %d)", x.Function, len(x.Args))
	}
	k, err := b.exprKind(x.Args[0])
	if err != nil {
		return err
	}
	if k != KindString {
		return fmt.Errorf("error[K145]: %s() requires a string argument (got %s)", x.Function, kindName(k))
	}
	return nil
}

// emitStringCodec lowers one Phase-152-B1 string builtin.
//
// The argument is a string, so it occupies two units (ptr, len) and the result
// comes back the same way. The call therefore uses the native user-call
// convention: units 0-1 in RDI/RSI, and the per-site diagnostic constants
// (file pointer, file length, line) in units 2-4, which is exactly what
// karkain_runtime_error takes after its two kind units.
//
// Every operand is staged through the frame first: evaluating the argument runs
// arbitrary expression code, and the diagnostic constants must survive it. The
// three staging slots live in the caller's frame below rsp, reached with
// lea, so rsp itself never moves.
func (b *Builder) emitStringCodec(x *parser.CallExpr, depth int) error {
	if err := b.checkStringCodecArgs(x); err != nil {
		return err
	}
	// Only the two DECODING builtins can raise: the reference reports
	// "invalid hex string" / "invalid base64 string". trim is a pure scan,
	// base64_encode_bytes always succeeds, and sha256_hex cannot fail at all,
	// so none of the three needs the reporter.
	needsReporter := x.Function == "hex_decode_bytes" || x.Function == "base64_decode_bytes"
	if needsReporter && !b.usesRuntimeError {
		return fmt.Errorf("error[K145]: internal: %s() needs the runtime-error reporter but usesRuntimeError is false (the pre-pass missed this program)", x.Function)
	}
	// Five staging units at the call site: arg ptr, arg len, file ptr, file
	// length, line. Evaluating the argument runs arbitrary expression code, so
	// the constants are materialised only afterwards.
	base := b.codecTemp
	if err := b.emitStr(x.Args[0], 0); err != nil {
		return err
	}
	b.e.StoreStack(RDI, base)
	b.e.StoreStack(RSI, base+8)
	b.rodataRef(RCX, b.sourceBase())
	b.e.StoreStack(RCX, base+16)
	b.e.MovRegImm32(RCX, uint32(len(b.sourceBase())))
	b.e.StoreStack(RCX, base+24)
	b.e.MovRegImm32(RCX, uint32(x.Line))
	b.e.StoreStack(RCX, base+32)

	// Units: RDI=ptr, RSI=len, RDX=filePtr, RCX=fileLen, R8=line. This is
	// exactly what karkain_runtime_error consumes after its two kind units.
	b.e.LoadStack(RDI, base)
	b.e.LoadStack(RSI, base+8)
	b.e.LoadStack(RDX, base+16)
	b.e.LoadStack(RCX, base+24)
	b.e.LoadStack(R8, base+32)
	b.e.Call(codecHelperLabel(x.Function))
	// The helpers return in the user-call convention (RAX=ptr, RDX=len);
	// move the pair into the string-value convention callers expect.
	b.e.MovRegReg(RDI, RAX)
	b.e.MovRegReg(RSI, RDX)
	return nil
}

// hexValueTable is a 256-entry lookup that maps a byte to its hex nibble
// value, with 0xFF marking every byte that is not a hex digit. Accepted input
// is exactly what the C23 reference accepts: 0-9, a-f and A-F.
//
// A table is used rather than a comparison chain because the backend already
// has a byte-indexed load (LoadScaled8) and no branchless range test, and
// because a wrong table is a *data* error that a differential against the
// reference catches on the first invalid input.
var hexValueTable = func() string {
	var t [256]byte
	for i := range t {
		t[i] = 0xFF
	}
	for c := byte('0'); c <= '9'; c++ {
		t[c] = c - '0'
	}
	for c := byte('a'); c <= 'f'; c++ {
		t[c] = c - 'a' + 10
	}
	for c := byte('A'); c <= 'F'; c++ {
		t[c] = c - 'A' + 10
	}
	return string(t[:])
}()

// base64Alphabet is the standard alphabet the C23 reference uses, including
// the '+' and '/' tail characters rather than the URL-safe '-_' variant.
// karkain_base64Encode in pkg/codegen/codegen.go names it inline; keeping one
// copy here is what lets the table lookup and the reference be compared
// character for character in the gate.
const base64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// emitBase64EncodeHelper emits karkain_base64_encode_bytes.
//
//	karkain_base64_encode_bytes(ptr, len, filePtr, fileLen, line) -> (ptr, len)
//
// It mirrors `karkain_base64Encode` in pkg/codegen/codegen.go. Like the hex
// decoder it is byte-oriented and must never route through runes: the input is
// an arbitrary byte string and every byte has to survive.
//
// The (filePtr, fileLen, line) units are accepted and ignored. emitStringCodec
// stages them uniformly for all four codecs, and this one cannot fail, so it
// has nothing to report -- the reference returns an empty string rather than
// raising.
func (b *Builder) emitBase64EncodeHelper() {
	const (
		offIn     = 0
		offN      = 8
		offOut    = 16
		offI      = 24
		offJ      = 32
		offAlpha  = 40
		offOutLen = 48
		offV      = 56
		// 72 is the smallest frame that covers offV (so the frame must reach 64)
		// AND has the parity a calling helper needs: 72 % 16 == 8, which leaves
		// rsp 16-byte aligned at this helper's outgoing `call alloc`. See
		// emitHexDecodeHelper for the measurement behind the rule -- frames of
		// 0 (mod 16) fault with STATUS_ACCESS_VIOLATION inside the callee.
		frameBytes = 72
	)
	groupLbl := b.fresh("b64$group")
	tailLbl := b.fresh("b64$tail")
	doneLbl := b.fresh("b64$done")
	oneLeft := b.fresh("b64$oneleft")
	tailDone := b.fresh("b64$taildone")

	b.e.Mark("karkain_base64_encode_bytes")
	b.e.SubRsp(frameBytes)
	b.e.StoreStack(RDI, offIn)
	b.e.StoreStack(RSI, offN)

	// outLen = ((n + 2) / 3) * 4, the same expression the reference uses, so
	// the zero-length case allocates zero and returns an empty string.
	b.e.LoadStack(RAX, offN)
	b.e.AddRegImm32(RAX, 2)
	b.e.Cqo()
	b.e.MovRegImm32(RCX, 3)
	b.e.DivReg(RCX)
	b.e.ShlRegImm(RAX, 2)
	b.e.StoreStack(RAX, offOutLen)
	b.e.MovRegReg(RDI, RAX)
	b.e.Call("alloc")
	b.e.StoreStack(RAX, offOut)
	b.rodataRef(R9, base64Alphabet)
	b.e.StoreStack(R9, offAlpha)

	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, offI)
	b.e.StoreStack(RAX, offJ)

	// Complete 3-byte groups: while i + 2 < n.
	b.e.Mark(groupLbl)
	b.e.LoadStack(R9, offI)
	b.e.LoadStack(R10, offN)
	b.e.AddRegImm32(R9, 2)
	b.e.CmpRegReg(R9, R10)
	b.e.Jae(tailLbl)
	// v = in[i]<<16 | in[i+1]<<8 | in[i+2], held in R9 for all four symbols.
	b.e.LoadStack(R10, offI)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.ShlRegImm(RAX, 16)
	b.e.MovRegReg(R9, RAX)
	b.e.LoadStack(R10, offI)
	b.e.IncReg(R10)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.ShlRegImm(RAX, 8)
	b.e.OrRegReg(R9, RAX)
	b.e.LoadStack(R10, offI)
	b.e.AddRegImm32(R10, 2)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.OrRegReg(R9, RAX)
	b.e.StoreStack(R9, offV)
	b.emitBase64Symbol(18, offOut, offJ, offAlpha, offV, 0)
	b.emitBase64Symbol(12, offOut, offJ, offAlpha, offV, 1)
	b.emitBase64Symbol(6, offOut, offJ, offAlpha, offV, 2)
	b.emitBase64Symbol(0, offOut, offJ, offAlpha, offV, 3)
	b.e.LoadStack(R9, offI)
	b.e.AddRegImm32(R9, 3)
	b.e.StoreStack(R9, offI)
	b.e.LoadStack(R9, offJ)
	b.e.AddRegImm32(R9, 4)
	b.e.StoreStack(R9, offJ)
	b.e.Jmp(groupLbl)

	// Remainder: 1 byte -> "XY==", 2 bytes -> "XYZ=". The main loop advances
	// by 3, so this runs at most once, but it is written as a loop so no
	// separate "already handled" state is needed.
	b.e.Mark(tailLbl)
	b.e.LoadStack(R9, offI)
	b.e.LoadStack(R10, offN)
	b.e.CmpRegReg(R9, R10)
	b.e.Jae(doneLbl)
	b.e.LoadStack(R10, offI)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.ShlRegImm(RAX, 16)
	b.e.StoreStack(RAX, offV)
	b.emitBase64Symbol(18, offOut, offJ, offAlpha, offV, 0)
	// Is a second input byte present? R9 is free here precisely because the
	// group lives in the frame: keeping it in a register meant this check
	// overwrote it and every remainder case encoded from the CURSOR.
	b.e.LoadStack(R9, offI)
	b.e.IncReg(R9)
	b.e.LoadStack(R10, offN)
	b.e.CmpRegReg(R9, R10)
	b.e.Jae(oneLeft)
	b.e.LoadStack(R10, offI)
	b.e.IncReg(R10)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.ShlRegImm(RAX, 8)
	b.e.LoadStack(R9, offV)
	b.e.OrRegReg(R9, RAX)
	b.e.StoreStack(R9, offV)
	b.emitBase64Symbol(12, offOut, offJ, offAlpha, offV, 1)
	b.emitBase64Symbol(6, offOut, offJ, offAlpha, offV, 2)
	b.emitBase64Pad(offOut, offJ, 3)
	b.e.Jmp(tailDone)
	b.e.Mark(oneLeft)
	b.emitBase64Symbol(12, offOut, offJ, offAlpha, offV, 1)
	b.emitBase64Pad(offOut, offJ, 2)
	b.emitBase64Pad(offOut, offJ, 3)
	b.e.Mark(tailDone)
	b.e.LoadStack(R9, offJ)
	b.e.AddRegImm32(R9, 4)
	b.e.StoreStack(R9, offJ)
	b.e.LoadStack(R9, offI)
	b.e.IncReg(R9)
	b.e.StoreStack(R9, offI)
	b.e.Jmp(tailLbl)

	b.e.Mark(doneLbl)
	b.e.LoadStack(RAX, offOut)
	b.e.LoadStack(RDX, offOutLen)
	b.e.AddRsp(frameBytes)
	b.e.Ret()
}

// emitBase64Symbol writes one output symbol for the 24-bit group held in the
// frame at offV: out[j+slot] = alphabet[(v >> shift) & 63].
//
// The group is read from the frame rather than held in a register because the
// remainder path needs R9 for the input cursor between emitting symbol 0 and
// symbol 1. Keeping v in a register there silently encoded the CURSOR instead.
func (b *Builder) emitBase64Symbol(shift byte, offOut, offJ, offAlpha, offV, slot int) {
	b.e.LoadStack(RAX, offV)
	b.e.ShrRegImm(RAX, shift)
	b.e.MovRegImm32(R10, 63)
	b.e.AndRegReg(RAX, R10)
	b.e.LoadStack(R11, offAlpha)
	b.e.LoadScaled8(RAX, R11, RAX, 1, 0)
	b.e.LoadStack(R10, offOut)
	b.e.LoadStack(R11, offJ)
	b.e.StoreScaled8(RAX, R10, R11, 1, slot)
}

// emitBase64Pad writes the '=' filler at out[j+slot].
func (b *Builder) emitBase64Pad(offOut, offJ, slot int) {
	b.e.MovRegImm32(RAX, '=')
	b.e.LoadStack(R10, offOut)
	b.e.LoadStack(R11, offJ)
	b.e.StoreScaled8(RAX, R10, R11, 1, slot)
}

// base64ValueTable maps a byte to its 6-bit Base64 value, with 0xFF marking
// every byte that is not part of the accepted alphabet.
//
// '=' maps to 0, exactly as the C23 reference does. That is not an oversight:
// karkain_base64Decode treats '=' as a zero-valued symbol and decides how many
// output bytes to emit by testing in[i+2] and in[i+3] against '=' directly. See
// emitBase64DecodeHelper for what that implies for padding.
var base64ValueTable = func() string {
	var t [256]byte
	for i := range t {
		t[i] = 0xFF
	}
	for c := byte('A'); c <= 'Z'; c++ {
		t[c] = c - 'A'
	}
	for c := byte('a'); c <= 'z'; c++ {
		t[c] = c - 'a' + 26
	}
	for c := byte('0'); c <= '9'; c++ {
		t[c] = c - '0' + 52
	}
	t['+'] = 62
	t['/'] = 63
	t['='] = 0
	return string(t[:])
}()

// emitBase64DecodeHelper emits karkain_base64_decode_bytes.
//
//	karkain_base64_decode_bytes(ptr, len, filePtr, fileLen, line) -> (ptr, len)
//
// It mirrors `karkain_base64Decode` in pkg/codegen/codegen.go, and that
// reference is the specification here. Validation is exactly the reference's
// two checks: the length must be a multiple of four, and every character must be
// in the alphabet or be '='.
//
// It does NOT check that padding is well formed, and neither does the
// reference. Because '=' decodes to the value 0 and the output count is decided
// by testing in[i+2]/in[i+3] against '=', these inputs are ACCEPTED and
// produce NUL bytes rather than raising:
//
//	"===="  "A==="  -> one 0x00 byte
//	"=AAA"  "AA=A"  -> two 0x00 bytes
//
// Adding RFC 4648 padding validation here would reject inputs the C23 engine
// accepts, which is a cross-engine divergence and not a fix. The leniency is
// pinned by TestPhase152B1_Base64DecodeLenientPadding so that it reads as a
// deliberate parity decision rather than an oversight.
func (b *Builder) emitBase64DecodeHelper() {
	const (
		offIn    = 0
		offN     = 8
		offOut   = 16
		offI     = 24
		offO     = 32
		offTab   = 40
		offV     = 48
		offFile  = 56
		offFileN = 64
		offLine  = 72
		// 88 is the smallest frame that covers offLine (so the frame must reach
		// 80 bytes) with the parity a CALLING helper needs: 88 % 16 == 8, which
		// leaves rsp 16-byte aligned at this helper's outgoing `call alloc`.
		// Phase 149's "round the frame to 16" rule is written for a LEAF helper,
		// which makes no call and is alignment-agnostic. This helper calls both
		// `alloc` and the reporter. Measured, not assumed: frames of 8 (mod 16)
		// work, frames of 0 (mod 16) fault with STATUS_ACCESS_VIOLATION inside
		// the callee. See emitHexDecodeHelper for the same measurement.
		frameBytes = 88
	)
	loopLbl := b.fresh("b64d$loop")
	doneLbl := b.fresh("b64d$done")
	notBad := b.fresh("b64d$notbad")
	lenLbl := b.fresh("b64d$badlen")
	symLbl := b.fresh("b64d$badsym")
	noByte2 := b.fresh("b64d$nob2")
	noByte3 := b.fresh("b64d$nob3")
	withByte2 := b.fresh("b64d$wb2")
	withByte3 := b.fresh("b64d$wb3")

	b.e.Mark("karkain_base64_decode_bytes")
	b.e.SubRsp(frameBytes)
	b.e.StoreStack(RDI, offIn)
	b.e.StoreStack(RSI, offN)
	b.e.StoreStack(RDX, offFile)
	b.e.StoreStack(RCX, offFileN)
	b.e.StoreStack(R8, offLine)

	// n % 4 != 0 is refused BEFORE anything is allocated, matching the
	// reference's ordering.
	b.e.LoadStack(RAX, offN)
	b.e.MovRegImm32(RCX, 3)
	b.e.AndRegReg(RAX, RCX)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jz(notBad)
	b.e.Jmp(lenLbl)
	b.e.Mark(notBad)

	// out = alloc(n / 4 * 3). The shift is exact because n % 4 == 0 here.
	b.e.LoadStack(RAX, offN)
	b.e.ShrRegImm(RAX, 2)
	b.e.MovRegReg(RCX, RAX)
	b.e.AddRegReg(RAX, RCX)
	b.e.AddRegReg(RAX, RCX)
	b.e.MovRegReg(RDI, RAX)
	b.e.Call("alloc")
	b.e.StoreStack(RAX, offOut)
	b.rodataRef(R9, base64ValueTable)
	b.e.StoreStack(R9, offTab)
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, offI)
	b.e.StoreStack(RAX, offO)

	b.e.Mark(loopLbl)
	b.e.LoadStack(R9, offI)
	b.e.LoadStack(R10, offN)
	b.e.CmpRegReg(R9, R10)
	b.e.Jae(doneLbl)
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, offV)

	// v = v0<<18 | v1<<12 | v2<<6 | v3, kept in a frame slot so the cursor and
	// table loads below cannot clobber it.
	b.emitBase64Value(0, 18, offIn, offI, offTab, offV, b.fresh("b64d$v0"), symLbl)
	b.emitBase64Value(1, 12, offIn, offI, offTab, offV, b.fresh("b64d$v1"), symLbl)
	b.emitBase64Value(2, 6, offIn, offI, offTab, offV, b.fresh("b64d$v2"), symLbl)
	b.emitBase64Value(3, 0, offIn, offI, offTab, offV, b.fresh("b64d$v3"), symLbl)

	b.emitBase64OutByte(16, offV, offOut, offO)

	// Byte 1 exists when in[i+2] != '='; byte 2 when in[i+3] != '='. These are
	// TWO INDEPENDENT conditions in the reference, not nested. Nesting them
	// only differs on malformed input -- "AA=A", where in[2] is '=' but in[3] is
	// not, and the reference still emits the third byte -- which is why every
	// well-formed vector passes either way and only the parity-pinned cases
	// catch it.
	b.e.LoadStack(R10, offI)
	b.e.AddRegImm32(R10, 2)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.CmpRegImm32(RAX, '=')
	b.e.Jnz(withByte2)
	b.e.Jmp(noByte2)
	b.e.Mark(withByte2)
	b.emitBase64OutByte(8, offV, offOut, offO)
	b.e.Mark(noByte2)

	b.e.LoadStack(R10, offI)
	b.e.AddRegImm32(R10, 3)
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.CmpRegImm32(RAX, '=')
	b.e.Jnz(withByte3)
	b.e.Jmp(noByte3)
	b.e.Mark(withByte3)
	b.emitBase64OutByte(0, offV, offOut, offO)
	b.e.Mark(noByte3)

	b.e.LoadStack(R9, offI)
	b.e.AddRegImm32(R9, 4)
	b.e.StoreStack(R9, offI)
	b.e.Jmp(loopLbl)
	b.e.Mark(doneLbl)

	// The result is the cursor, not n/4*3: padding shortens the output.
	b.e.LoadStack(RAX, offOut)
	b.e.LoadStack(RDX, offO)
	b.e.AddRsp(frameBytes)
	b.e.Ret()

	b.e.Mark(symLbl)
	b.raiseCodecError("invalid base64 string", offFile, offFileN, offLine)
	b.e.Mark(lenLbl)
	b.raiseCodecError("invalid base64 string (length)", offFile, offFileN, offLine)
}

// emitBase64Value decodes in[i+idx] through the value table and ORs
// (value << shift) into the 24-bit group in the frame slot offV.
//
// A table entry of 0xFF is not an accepted symbol and branches to errLbl.
// hasLbl must be unique per call site.
func (b *Builder) emitBase64Value(idx, shift byte, offIn, offI, offTab, offV int, hasLbl, errLbl string) {
	b.e.LoadStack(R10, offI)
	b.e.AddRegImm32(R10, int32(idx))
	b.e.LoadStack(R11, offIn)
	b.e.LoadScaled8(RAX, R11, R10, 1, 0)
	b.e.LoadStack(R11, offTab)
	b.e.LoadScaled8(RAX, R11, RAX, 1, 0)
	b.e.CmpRegImm32(RAX, 0xFF)
	b.e.Jnz(hasLbl)
	b.e.Jmp(errLbl)
	b.e.Mark(hasLbl)
	b.e.LoadStack(R9, offV)
	b.e.ShlRegImm(RAX, shift)
	b.e.OrRegReg(R9, RAX)
	b.e.StoreStack(R9, offV)
}

// emitBase64OutByte stores (v >> shift)'s low byte at out[o] and advances o.
func (b *Builder) emitBase64OutByte(shift byte, offV, offOut, offO int) {
	b.e.LoadStack(R9, offV)
	b.e.ShrRegImm(R9, shift)
	b.e.LoadStack(R10, offOut)
	b.e.LoadStack(R11, offO)
	b.e.StoreScaled8(R9, R10, R11, 1, 0)
	b.e.LoadStack(R9, offO)
	b.e.IncReg(R9)
	b.e.StoreStack(R9, offO)
}

// emitHexDecodeHelper emits karkain_hex_decode_bytes.
//
//	karkain_hex_decode_bytes(ptr, len, filePtr, fileLen, line) -> (ptr, len)
//
// It mirrors `karkain_hexDecode` in pkg/codegen/codegen.go, including the two
// DISTINCT diagnostics that reference emits: an odd length reports
// "invalid hex string (odd length)" and a bad digit reports
// "invalid hex string". Collapsing them would be a parity defect, not a
// simplification.
//
// Unlike trim this cannot be a view: the result is n/2 bytes that do not
// exist contiguously in the input, so it allocates from the arena. That is why
// the codec arena contribution is added to heapSize.
func (b *Builder) emitHexDecodeHelper() {
	const (
		offIn    = 0
		offN     = 8
		offFile  = 16
		offFileN = 24
		offLine  = 32
		offI     = 40
		offOut   = 48
		offTab   = 56
		offH     = 64
		// The frame is 88, not a round 96, and the reason is load-bearing.
		// Phase 149's rule ("round the frame to 16 on Windows") is written for
		// a LEAF helper, which makes no call and so is alignment-agnostic. This
		// helper calls two others (alloc and the reporter), so its OUTGOING call
		// site must be 16-byte aligned -- a Win64 requirement, since kernel32
		// faulted on misaligned entry. A helper is entered with rsp == 8 (mod
		// 16) after the call pushed the return address, so the frame must be
		// 8 (mod 16) to leave rsp == 0 at that call site.
		//
		// Measured, not assumed: frameBytes 88 and 104 (both 8 mod 16) make the
		// reporter work; 96 and 112 (both 0 mod 16) fault with
		// STATUS_ACCESS_VIOLATION inside karkain_runtime_error. 88 is the
		// smallest value above the highest slot (offH = 64, so 72 would do)
		// that also has the required parity.
		frameBytes = 88
	)
	loopLbl := b.fresh("hex$loop")
	doneLbl := b.fresh("hex$done")
	notOdd := b.fresh("hex$notodd")
	oddLbl := b.fresh("hex$odd")
	badLbl := b.fresh("hex$bad")
	haveH := b.fresh("hex$haveh")
	haveL := b.fresh("hex$havel")

	b.e.Mark("karkain_hex_decode_bytes")
	b.e.SubRsp(frameBytes)
	b.e.StoreStack(RDI, offIn)
	b.e.StoreStack(RSI, offN)
	b.e.StoreStack(RDX, offFile)
	b.e.StoreStack(RCX, offFileN)
	b.e.StoreStack(R8, offLine)

	// Odd length is refused before anything is allocated, matching the
	// reference's ordering.
	b.e.LoadStack(RAX, offN)
	b.e.MovRegImm32(RCX, 1)
	b.e.AndRegReg(RAX, RCX)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jz(notOdd)
	b.e.Jmp(oddLbl)
	b.e.Mark(notOdd)

	// out = alloc(n / 2)
	b.e.LoadStack(RAX, offN)
	b.e.ShrRegImm(RAX, 1)
	b.e.MovRegReg(RDI, RAX)
	b.e.Call("alloc")
	b.e.StoreStack(RAX, offOut)
	b.rodataRef(R9, hexValueTable)
	b.e.StoreStack(R9, offTab)

	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, offI)
	b.e.Mark(loopLbl)
	b.e.LoadStack(R9, offI)
	b.e.LoadStack(R10, offN)
	b.e.CmpRegReg(R9, R10)
	b.e.Jae(doneLbl)

	// high nibble = tab[in[i]]
	b.e.LoadStack(R10, offIn)
	b.e.LoadScaled8(RAX, R10, R9, 1, 0)
	b.e.LoadStack(R11, offTab)
	b.e.LoadScaled8(RAX, R11, RAX, 1, 0)
	b.e.CmpRegImm32(RAX, 0xFF)
	b.e.Jnz(haveH)
	b.e.Jmp(badLbl)
	b.e.Mark(haveH)
	b.e.StoreStack(RAX, offH)

	// low nibble = tab[in[i+1]]
	b.e.LoadStack(R9, offI)
	b.e.IncReg(R9)
	b.e.LoadStack(R10, offIn)
	b.e.LoadScaled8(RAX, R10, R9, 1, 0)
	b.e.LoadStack(R11, offTab)
	b.e.LoadScaled8(RAX, R11, RAX, 1, 0)
	b.e.CmpRegImm32(RAX, 0xFF)
	b.e.Jnz(haveL)
	b.e.Jmp(badLbl)
	b.e.Mark(haveL)

	// out[i/2] = (h << 4) | l
	b.e.LoadStack(R9, offH)
	b.e.ShlRegImm(R9, 4)
	b.e.OrRegReg(R9, RAX)
	b.e.LoadStack(R10, offI)
	b.e.ShrRegImm(R10, 1)
	b.e.LoadStack(R11, offOut)
	b.e.StoreScaled8(R9, R11, R10, 1, 0)

	b.e.LoadStack(R9, offI)
	b.e.AddRegImm32(R9, 2)
	b.e.StoreStack(R9, offI)
	b.e.Jmp(loopLbl)
	b.e.Mark(doneLbl)

	// Result: the allocated block and n/2 bytes, in the string-return
	// convention (RAX=ptr, RDX=len).
	b.e.LoadStack(RAX, offOut)
	b.e.LoadStack(RDX, offN)
	b.e.ShrRegImm(RDX, 1)
	b.e.AddRsp(frameBytes)
	b.e.Ret()

	// Both diagnostics go through the shared Phase-152-B0 reporter, which
	// exits with code 1. The AddRsp/Ret after each call is unreachable in
	// practice and exists only so the frame is balanced if it ever returns.
	b.e.Mark(badLbl)
	b.raiseCodecError("invalid hex string", offFile, offFileN, offLine)
	b.e.Mark(oddLbl)
	b.raiseCodecError("invalid hex string (odd length)", offFile, offFileN, offLine)
}

// raiseCodecError loads the two argument forms karkain_runtime_error takes --
// (kindPtr, kindLen) in RDI/RSI and (filePtr, fileLen, line) in RDX/RCX/R8 --
// and calls it. R9 is the scratch for the rodata pointer because RSI is about
// to hold the length.
func (b *Builder) raiseCodecError(kind string, offFile, offFileN, offLine int) {
	b.e.MovRegImm32(RDI, 2)
	b.rodataRef(R9, kind)
	b.e.MovRegReg(RSI, R9)
	b.e.AddRegImm32(RSI, int32(len(kind)))
	b.e.LoadStack(RDX, offFile)
	b.e.LoadStack(RCX, offFileN)
	b.e.LoadStack(R8, offLine)
	b.e.Call("karkain_runtime_error")
}

func codecHelperLabel(fn string) string {
	switch fn {
	case "trim":
		return "karkain_trim"
	case "hex_decode_bytes":
		return "karkain_hex_decode_bytes"
	case "base64_encode_bytes":
		return "karkain_base64_encode_bytes"
	case "base64_decode_bytes":
		return "karkain_base64_decode_bytes"
	case "sha256_hex":
		return "karkain_sha256_hex"
	}
	return "karkain_trim"
}

// emitTrimHelper emits karkain_trim.
//
//	karkain_trim(ptr, len) -> (ptr, len)
//
// Mirrors `Value karkain_trim(Value str)` in pkg/codegen/codegen.go: leading and
// trailing SPACE, TAB, CR and LF are removed. It differs from the C version in
// one deliberate, non-observable way: the C version mallocs a copy, while this
// returns a VIEW of the same bytes, exactly as Phase 150B2's string slice already
// does. Karkain strings are immutable (ptr, len) pairs with no mutation surface,
// so the two are indistinguishable to a program, and a view needs no allocation
// and therefore no arena bound.
//
// The empty and whitespace-only cases need no special branch: the leading scan
// runs past the end pointer, `end` stays below `start`, and the result length
// computes to zero.
func (b *Builder) emitTrimHelper() {
	const frameBytes = 64
	offPtr := 0
	offEnd := 8
	offStart := 16
	offArgLen := 24

	b.e.Mark("karkain_trim")
	b.e.SubRsp(frameBytes)
	b.e.StoreStack(RDI, offPtr)
	b.e.StoreStack(RSI, offArgLen)
	// end = ptr + len - 1; for len == 0 this underflows to ptr-1, which is
	// exactly what makes every comparison below fail and yields length 0.
	b.e.MovRegReg(RAX, RDI)
	b.e.AddRegReg(RAX, RSI)
	b.e.DecReg(RAX)
	b.e.StoreStack(RAX, offEnd)
	// start = ptr
	//
	// start and end are BOTH absolute byte POINTERS into the string, never
	// indices. That is what makes the rest of the helper consistent: the
	// trailing scan reads the byte AT its cursor, IncReg/DecReg move a cursor
	// by one byte, and the result length is `end - start + 1` -- a difference
	// of two pointers. Reading the leading cursor with the scaled SIB form
	// (`[rdi + rcx]`, treating it as an index) therefore computed
	// `[ptr + ptr]`, a wild address that faulted with STATUS_ACCESS_VIOLATION
	// on every non-empty input. The empty input never faulted because the
	// guard `start > end` is true before the first read.
	b.e.MovRegReg(RAX, RDI)
	b.e.StoreStack(RAX, offStart)

	// Leading scan: while start <= end and the byte IS white, start++.
	// Each whitespace test jumps to the shared advance label on a MATCH, and
	// a single fall-through `Jmp(leadDone)` exits the scan. See the note on
	// that fall-through for why chaining per-test exits does not work.
	leadLoop := b.fresh("trim$lead")
	leadDone := b.fresh("trim$leaddone")
	leadAdvance := b.fresh("trim$leadadv")
	b.e.Mark(leadLoop)
	b.e.LoadStack(RCX, offStart)
	b.e.LoadStack(RAX, offEnd)
	b.e.CmpRegReg(RCX, RAX)
	b.e.Jg(leadDone)
	b.e.MovzxRegMem8(RAX, RCX, 0)
	b.e.CmpRegImm32(RAX, ' ')
	b.e.Jz(leadAdvance)
	b.e.CmpRegImm32(RAX, '\t')
	b.e.Jz(leadAdvance)
	b.e.CmpRegImm32(RAX, '\n')
	b.e.Jz(leadAdvance)
	b.e.CmpRegImm32(RAX, '\r')
	b.e.Jz(leadAdvance)
	// Not whitespace: the scan is done. This fall-through is required --
	// chaining `cmp; jnz exit` instead would exit on the FIRST character that
	// is not the one just tested, so a space would exit on the tab test and
	// the loop would never advance anything.
	b.e.Jmp(leadDone)
	b.e.Mark(leadAdvance)
	b.e.IncReg(RCX)
	b.e.StoreStack(RCX, offStart)
	b.e.Jmp(leadLoop)
	b.e.Mark(leadDone)

	// Trailing scan: while end >= start and the byte IS white, end--.
	tailLoop := b.fresh("trim$tail")
	tailDone := b.fresh("trim$taildone")
	tailAdvance := b.fresh("trim$tailadv")
	b.e.Mark(tailLoop)
	b.e.LoadStack(RCX, offEnd)
	b.e.LoadStack(RAX, offStart)
	b.e.CmpRegReg(RCX, RAX)
	b.e.Jl(tailDone)
	// The trailing cursor is an ABSOLUTE pointer (offEnd holds ptr+len-1),
	// not an index, so it must be read base+disp. Feeding it as a SIB index
	// computed [rdi + (ptr+len-1)] -- a wild address, and the program died
	// with STATUS_ACCESS_VIOLATION on the first trailing byte.
	b.e.MovzxRegMem8(RAX, RCX, 0)
	b.e.CmpRegImm32(RAX, ' ')
	b.e.Jz(tailAdvance)
	b.e.CmpRegImm32(RAX, '\t')
	b.e.Jz(tailAdvance)
	b.e.CmpRegImm32(RAX, '\n')
	b.e.Jz(tailAdvance)
	b.e.CmpRegImm32(RAX, '\r')
	b.e.Jz(tailAdvance)
	b.e.Jmp(tailDone)
	b.e.Mark(tailAdvance)
	b.e.DecReg(RCX)
	b.e.StoreStack(RCX, offEnd)
	b.e.Jmp(tailLoop)
	b.e.Mark(tailDone)

	// Result length = end - start + 1 when end >= start, else 0.
	finalLbl := b.fresh("trim$final")
	b.e.LoadStack(RCX, offEnd)
	b.e.LoadStack(RAX, offStart)
	b.e.CmpRegReg(RCX, RAX)
	emptyLbl := b.fresh("trim$empty")
	b.e.Jl(emptyLbl)
	b.e.SubRegReg(RCX, RAX)
	b.e.IncReg(RCX)
	b.e.Jmp(finalLbl)
	b.e.Mark(emptyLbl)
	b.e.XorRegReg(RCX)
	b.e.Mark(finalLbl)

	// Return (start, length) in the native user-call convention, which is
	// RAX=ptr, RDX=len -- NOT the (RDI, RSI) ARGUMENT convention. emitStr
	// moves the pair across afterwards.
	//
	// The length is computed in RCX, so it MUST be moved to RDX here: the
	// sub-expression and the two exit paths leave it in RCX and nothing else
	// writes RDX, so omitting this silently returns whatever the caller had
	// left there, which prints the string followed by NULs to the end of the
	// page.
	b.e.MovRegReg(RDX, RCX)
	b.e.LoadStack(RAX, offStart)
	b.e.AddRsp(frameBytes)
	b.e.Ret()
}

// emitRuntimeErrorHelper emits the Phase-100 runtime-error reporter.
//
//	karkain_runtime_error(kindPtr, kindLen, filePtr, fileLen, line)
//
// It reproduces the C23 diagnostic byte for byte:
//
//	runtime error: <kind> at <file>:<line>\n
//
// written to STDERR, then exit(1). The five arguments arrive in the native
// user-call convention (RDI, RSI, RDX, RCX, R8 -- units 0-4 of argRegs, the
// same packing emitCallValue uses), with a string passed as its (ptr, len)
// pair, exactly as everywhere else in this backend.
//
// It deliberately does NOT reproduce the Phase-101 stack trace: frame
// bookkeeping (karkain_frame_enter/leave) is a separate contract and the
// codecs' diagnostics are the Phase-100 shape.
//
// The incoming arguments are spilled to the frame first because every write
// goes through emitWriteStderr, which on PE calls two kernel32 functions that
// clobber RCX/RDX/R8-R11.
func (b *Builder) emitRuntimeErrorHelper() {
	const (
		offKindPtr = 0
		offKindLen = 8
		offFilePtr = 16
		offFileLen = 24
		offLine    = 32
		offDigits  = 40 // 24 bytes of digit scratch, written backwards from +64
		frameBytes = 64
	)
	b.e.Mark("karkain_runtime_error")
	b.e.SubRsp(frameBytes)
	b.e.StoreStack(RDI, offKindPtr)
	b.e.StoreStack(RSI, offKindLen)
	b.e.StoreStack(RDX, offFilePtr)
	b.e.StoreStack(RCX, offFileLen)
	b.e.StoreStack(R8, offLine)

	// "runtime error: "
	b.e.MovRegImm32(RDI, 2)
	b.rodataRef(RSI, "runtime error: ")
	b.e.MovRegImm32(RDX, uint32(len("runtime error: ")))
	b.emitWriteStderr()

	// <kind>
	b.e.LoadStack(RSI, offKindPtr)
	b.e.LoadStack(RDX, offKindLen)
	b.e.MovRegImm32(RDI, 2)
	b.emitWriteStderr()

	// " at "
	b.e.MovRegImm32(RDI, 2)
	b.rodataRef(RSI, " at ")
	b.e.MovRegImm32(RDX, uint32(len(" at ")))
	b.emitWriteStderr()

	// <file>
	b.e.LoadStack(RSI, offFilePtr)
	b.e.LoadStack(RDX, offFileLen)
	b.e.MovRegImm32(RDI, 2)
	b.emitWriteStderr()

	// ":"
	b.e.MovRegImm32(RDI, 2)
	b.rodataRef(RSI, ":")
	b.e.MovRegImm32(RDX, 1)
	b.emitWriteStderr()

	// <line> as decimal. The same divide-by-10 digit loop print_int uses:
	// value in RAX, divisor 10 in RCX, digits written backwards from the top
	// of the frame so the count is end-pointer minus start-pointer. The line is
	// always > 0 (a call site with no line reports the kind alone), so no sign
	// handling is needed and the loop cannot underflow the digit area.
	b.e.LoadStack(RAX, offLine)
	b.e.LeaRegStack(RSI, frameBytes)
	b.e.MovRegImm32(RCX, 10)
	loopLbl := b.fresh("rtline$loop")
	b.e.Mark(loopLbl)
	b.e.Cqo()
	b.e.DivReg(RCX)
	b.e.AddRegImm32(RDX, '0')
	b.e.DecReg(RSI)
	b.e.StoreMem8(RSI, RDX)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jnz(loopLbl)
	// RDX = byte count = (frame top) - RSI, with RSI still the start pointer.
	b.e.LeaRegStack(RDX, frameBytes)
	b.e.SubRegReg(RDX, RSI)
	b.e.MovRegImm32(RDI, 2)
	b.emitWriteStderr()

	// "\n"
	b.e.MovRegImm32(RDI, 2)
	b.rodataRef(RSI, "\n")
	b.e.MovRegImm32(RDX, 1)
	b.emitWriteStderr()

	// exit(1) -- Phase 100 ends the diagnostic with exit code 1.
	b.emitExitWithCode(1)
	b.e.AddRsp(frameBytes)
	b.e.Ret()
}

// emitAllocHelper emits the Phase-150B bump allocator.
//
//	alloc(n)  ; RDI = n -> RAX = block of n bytes, or Int3 on exhaustion
//
// The arena is a 16-byte header ([cursor][limit]) followed by the data
// area, carried in a writable segment. Both addresses are absolute, and
// both are re-materialised here from link-time constants on every call, so
// nothing depends on caller-saved registers surviving the call. There is no
// free(): the arena is bump-only, which is sufficient for the compile-time
// bounded allocations 150B performs (string concat results, push results)
// and keeps the invariant "total live bytes <= arena size" checkable at
// compile time. Exhaustion is an Int3 ΓÇö loud, never a silent overlap.
func (b *Builder) emitAllocHelper() {
	haveLbl := b.fresh("alloc$have")
	oomLbl := b.fresh("alloc$oom")
	doneLbl := b.fresh("alloc$done")
	b.e.Mark("alloc")
	// R10 = arena base, R11 = arena end: both from link-time imm64 patches
	// that the container resolves (and, on PE, that the DIR64 fixups cover).
	b.heapRef(R10, 0)
	b.heapRef(R11, heapHeaderLen+b.heapSize)
	b.e.LoadBaseOff(RAX, R10, heapCursorOff)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jnz(haveLbl)
	// First call: the cursor is zero in the image, so start it after the
	// header. No separate init step, and no re-initialisation after that
	// because the stored cursor is non-zero from here on.
	b.e.MovRegReg(RAX, R10)
	b.e.AddRegImm32(RAX, heapHeaderLen)
	b.e.StoreBaseOff(RAX, R10, heapCursorOff)
	b.e.Mark(haveLbl)
	// new = cursor + n, rejected if it passes the limit. `ja` (unsigned
	// above) also catches the wraparound when n is absurd.
	b.e.MovRegReg(RCX, RDI)
	b.e.AddRegReg(RCX, RAX)
	b.e.CmpRegReg(RCX, R11)
	b.e.Ja(oomLbl)
	b.e.StoreBaseOff(RCX, R10, heapCursorOff)
	// RAX already holds the block start (the pre-bump cursor) on both paths
	// through here: the loaded cursor, or arena+16 on the first call. The
	// bumped cursor lives in RCX and goes to the arena, so the return value
	// is untouched.
	b.e.Jmp(doneLbl)
	b.e.Mark(oomLbl)
	b.e.Int3()
	b.e.Mark(doneLbl)
	b.e.Ret()
}

// emitMapHelpers emits the map runtime routines (Phase 150B3c). They are
// gated on usesMap, so a program without a map never grows a byte.
//
// The three routines share one calling convention (System V, matching every
// other helper in this file): arguments in RDI/RSI/RDX/RCX, result in RAX, and
// the caller's rsp is untouched throughout.
//
//	map_find(map, key)      -> RAX = entry address, or 0 when absent
//	map_set(map, key, v0, v1) -> stores the pair, appending if needed
//	map_get(map, key)       -> RAX = value0, RDX = value1
func (b *Builder) emitMapHelpers() {
	if !b.usesMap {
		return
	}
	b.emitMapFind()
	b.emitMapSet()
	b.emitMapGet()
}

// emitMapFind scans the entries and returns the address of the one whose key
// matches, or 0. RDI = map address, RSI = key. RAX = result.
//
// RAX already holds the entry address at the moment the key matches, so there
// is no recompute and no second path to keep in agreement. RDI and RSI are
// never written, so a caller can rely on them surviving (map_set depends on
// this to keep the map address across the call).
func (b *Builder) emitMapFind() {
	loop := b.fresh("mapfind")
	found := b.fresh("mapfind$found")
	notFound := b.fresh("mapfind$miss")
	b.e.Mark("map_find")
	// R8 = map, RCX = index, R9 = count.
	b.e.MovRegReg(R8, RDI)
	b.e.XorRegReg(RCX)
	b.e.LoadBaseOff(R9, R8, mapCountOff)
	b.e.Mark(loop)
	b.e.CmpRegReg(RCX, R9)
	b.e.Jge(notFound)
	// entry = map + mapHeaderBytes + index*mapEntryBytes
	b.e.MovRegReg(RAX, RCX)
	b.e.ShlRegImm(RAX, mapEntryShift)
	b.e.AddRegReg(RAX, R8)
	b.e.AddRegImm32(RAX, mapHeaderBytes)
	b.e.LoadBaseOff(RDX, RAX, 0) // candidate key
	b.e.CmpRegReg(RDX, RSI)
	b.e.Jz(found)
	b.e.IncReg(RCX)
	b.e.Jmp(loop)
	b.e.Mark(found)
	b.e.Ret()
	b.e.Mark(notFound)
	b.e.XorRegReg(RAX)
	b.e.Ret()
}

// emitMapSet stores key -> (v0, v1), appending when the key is absent.
// RDI = map, RSI = key, RDX = value0, RCX = value1.
//
// map_find clobbers RDX and RCX, so the value pair is staged in a 16-byte
// helper frame first. That frame is entirely internal: the helper restores rsp
// on every path, so the caller's frame-relative slots are never disturbed (the
// Phase-147 rsp rule holds for helpers as well as for expressions).
//
// The append path checks CAPACITY before writing, and traps with a loud Int3 on
// overflow rather than overwriting another entry. The arena bound sizes every
// map's capacity to cover each reachable insertion (see scanMapUsage), so for a
// program that compiles this trap is unreachable.
func (b *Builder) emitMapSet() {
	full := b.fresh("mapset$full")
	appended := b.fresh("mapset$appended")
	b.e.Mark("map_set")
	b.e.SubRsp(16)
	b.e.StoreStack(RDX, 0)
	b.e.StoreStack(RCX, 8)
	b.e.Call("map_find")
	b.e.TestRegReg(RAX, RAX)
	b.e.Jz(appended)
	// Existing entry: overwrite key and both value units.
	b.e.StoreBaseOff(RSI, RAX, mapKeyOff)
	b.e.LoadStack(RDX, 0)
	b.e.StoreBaseOff(RDX, RAX, mapVal0Off)
	b.e.LoadStack(RDX, 8)
	b.e.StoreBaseOff(RDX, RAX, mapVal1Off)
	b.e.AddRsp(16)
	b.e.Ret()
	b.e.Mark(appended)
	// RDI still holds the map (map_find never writes it).
	b.e.LoadBaseOff(R8, RDI, mapCountOff)
	b.e.LoadBaseOff(R9, RDI, mapCapOff)
	b.e.CmpRegReg(R8, R9)
	b.e.Jae(full)
	// entry = map + mapHeaderBytes + count*mapEntryBytes
	b.e.MovRegReg(RCX, R8)
	b.e.ShlRegImm(RCX, mapEntryShift)
	b.e.AddRegReg(RCX, RDI)
	b.e.AddRegImm32(RCX, mapHeaderBytes)
	b.e.StoreBaseOff(RSI, RCX, mapKeyOff)
	b.e.LoadStack(RDX, 0)
	b.e.StoreBaseOff(RDX, RCX, mapVal0Off)
	b.e.LoadStack(RDX, 8)
	b.e.StoreBaseOff(RDX, RCX, mapVal1Off)
	b.e.IncReg(R8)
	b.e.StoreBaseOff(R8, RDI, mapCountOff)
	b.e.AddRsp(16)
	b.e.Ret()
	b.e.Mark(full)
	b.e.Int3()
	b.e.AddRsp(16)
	b.e.Ret()
}

// emitMapGet returns the value pair for a key. RDI = map, RSI = key.
// RAX = value0, RDX = value1.
//
// A miss yields (0, 0), matching the C runtime's make_int(0) default for an
// absent key, so a read of a missing key behaves identically on both engines.
func (b *Builder) emitMapGet() {
	miss := b.fresh("mapget$miss")
	have := b.fresh("mapget$have")
	b.e.Mark("map_get")
	b.e.Call("map_find")
	b.e.TestRegReg(RAX, RAX)
	b.e.Jz(miss)
	// R8 = entry, so loading into RAX cannot destroy the base.
	b.e.MovRegReg(R8, RAX)
	b.e.LoadBaseOff(RAX, R8, mapVal0Off)
	b.e.LoadBaseOff(RDX, R8, mapVal1Off)
	b.e.Mark(have)
	b.e.Ret()
	b.e.Mark(miss)
	b.e.XorRegReg(RAX)
	b.e.XorRegReg(RDX)
	b.e.Ret()
}

// emitMapLiteral materializes a map literal bound to name (Phase 150B3c).
//
// The arena block is one allocation: a 2-unit header followed by mapCap
// entries, where mapCap is the GLOBAL maximum over the program (see
// scanMapUsage). Allocating the maximum for every map is what removes the need
// to prove which map a later insert targets; the cost is arena bytes, never
// correctness.
//
// The header's capacity is written here once. `count` starts at zero, and the
// arena is a fresh zeroed region, so it is stored explicitly rather than
// assumed.
func (b *Builder) emitMapLiteral(name string, x *parser.MapLiteral) error {
	if len(x.Keys) != len(x.Values) {
		return fmt.Errorf("error[K145]: map literal has %d keys but %d values", len(x.Keys), len(x.Values))
	}
	if b.mapCap < len(x.Keys) {
		return fmt.Errorf("error[K145]: map literal has %d entries but the computed capacity is %d", len(x.Keys), b.mapCap)
	}
	// Validate every entry BEFORE allocating, so a rejected map never
	// consumes arena space.
	vk, err := b.mapValueKind(name)
	if err != nil {
		return err
	}
	for i := range x.Keys {
		kk, err := b.exprKind(x.Keys[i])
		if err != nil {
			return err
		}
		if kk != KindInt {
			return fmt.Errorf("error[K145]: map key %d must be an int (got %s)", i, kindName(kk))
		}
		vkk, err := b.exprKind(x.Values[i])
		if err != nil {
			return err
		}
		if vkk != vk {
			return fmt.Errorf("error[K145]: map value %d is %s but the map's values are %s", i, kindName(vkk), kindName(vk))
		}
	}
	off := b.slots[name]
	// size = mapHeaderBytes + mapCap*mapEntryBytes
	b.e.MovRegImm64(RDI, uint64(mapHeaderBytes+b.mapCap*mapEntryBytes))
	b.e.Call("alloc")
	b.e.StoreStack(RAX, off)
	// capacity = mapCap. The map address is reloaded before each store
	// because evaluating a value can clobber RAX.
	b.e.LoadStack(RBX, off)
	b.e.MovRegImm64(RCX, uint64(b.mapCap))
	b.e.StoreBaseOff(RCX, RBX, mapCapOff)
	for i := range x.Keys {
		if err := b.emitMapInsertEntry(x.Keys[i], x.Values[i], vk, off); err != nil {
			return err
		}
	}
	return nil
}

// emitMapSet stores one entry into the map bound at slot `off`. It is shared by
// the literal (which inserts every pair) and by `m[k] = v`, so both paths get
// the same key comparison, the same capacity check and the same diagnostics.
func (b *Builder) emitMapInsertEntry(key, val parser.Node, vk, off int) error {
	// The key is an int, evaluated into RSI; the value goes in the pair.
	//
	// Phase 150C: the key is STAGED in the frame rather than left in a
	// register, because the value is a second independent expression and
	// emitExpr leaves its result in RAX too. Evaluating the value in place
	// therefore destroyed the key before map_set ever saw it: RSI held
	// whatever the value expression left there, so every stored pair was
	// filed under a junk key. Reads then always missed (a missing key is
	// 0, which is why the failures looked like "map reads return 0"), and a
	// literal with two entries filed BOTH pairs under the same junk key, so
	// the second overwrote the first and len() reported 1 instead of 2.
	if err := b.emitExpr(key, 0); err != nil {
		return err
	}
	b.e.StoreStack(RAX, b.mapStage)
	if vk == KindString {
		if err := b.emitStr(val, 0); err != nil {
			return err
		}
		// RDI/RSI/RSI/RSI are the map/key/value0/value1 registers, but the
		// map address must be loaded into RDI without losing the value pair,
		// so both are staged in the frame first.
		base := b.strTemp
		if base == 0 && !b.usesConcat && !b.usesStrEq && !b.usesStrSlice && !b.usesPush && !b.usesStrField {
			return fmt.Errorf("error[K145]: internal: map string value reached without the string staging area")
		}
		b.e.StoreStack(RDI, base)
		b.e.StoreStack(RSI, base+8)
		b.e.LoadStack(RDI, off)
		b.e.LoadStack(RSI, base)
		b.e.LoadStack(RDX, base+8)
		b.e.XorRegReg(RCX)
		b.e.Call("map_set")
		return nil
	}
	if err := b.emitExpr(val, 0); err != nil {
		return err
	}
	b.e.MovRegReg(RDX, RAX)
	// The key comes back from its frame slot -- see the note above on why it
	// cannot simply be evaluated in place, and why a register would not do
	// either (the value expression is free to use RSI).
	b.e.LoadStack(RSI, b.mapStage)
	// RDI = map address. Load it after the value is in RDX.
	b.e.LoadStack(RDI, off)
	b.e.XorRegReg(RCX)
	b.e.Call("map_set")
	return nil
}

// emitMapIndex lowers `m[k]` over a map (Phase 150B3c) to the entry's value.
//
// The result convention depends on the value kind: an int value is the single
// unit in RAX, a string value is the (RAX, RDX) pair that map_get returns.
// A miss yields 0 (or an empty string) exactly as the C runtime does.
func (b *Builder) emitMapIndex(x *parser.IndexExpr, depth int) error {
	id, ok := x.Left.(*parser.Identifier)
	if !ok {
		return fmt.Errorf("error[K145]: map index target must be a variable (got %T)", x.Left)
	}
	kk, err := b.exprKind(x.Index)
	if err != nil {
		return err
	}
	if kk != KindInt {
		return fmt.Errorf("error[K145]: map key must be an int (got %s)", kindName(kk))
	}
	vk, err := b.mapValueKind(id.Name)
	if err != nil {
		return err
	}
	if err := b.emitExpr(x.Index, depth); err != nil {
		return err
	}
	b.e.MovRegReg(RSI, RAX)
	off, ok := b.slots[id.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
	}
	b.e.LoadStack(RDI, off)
	b.e.Call("map_get")
	// map_get leaves value0 in RAX and value1 in RDX. For an int value the
	// contract is the single RAX unit, which is already correct; a string
	// value is the (RAX, RDX) pair, which the string paths move into their
	// own (RDI, RSI) convention.
	if vk == KindString {
		b.e.MovRegReg(RDI, RAX)
		b.e.MovRegReg(RSI, RDX)
	}
	return nil
}

// emitMapInsert lowers `m[k] = v` (Phase 150B3c).
func (b *Builder) emitMapInsert(x *parser.IndexExpr, val parser.Node) error {
	if b.mapInLoop {
		return fmt.Errorf("error[K145]: map insertion inside a loop is not supported on the native target (map capacity is sized at compile time, so a repeated insert cannot be bounded)")
	}
	id, ok := x.Left.(*parser.Identifier)
	if !ok {
		return fmt.Errorf("error[K145]: map index target must be a variable (got %T)", x.Left)
	}
	kk, err := b.exprKind(x.Index)
	if err != nil {
		return err
	}
	if kk != KindInt {
		return fmt.Errorf("error[K145]: map key must be an int (got %s)", kindName(kk))
	}
	vk, err := b.mapValueKind(id.Name)
	if err != nil {
		return err
	}
	got, err := b.exprKind(val)
	if err != nil {
		return err
	}
	if got != vk {
		return fmt.Errorf("error[K145]: map value is %s but the map's values are %s", kindName(got), kindName(vk))
	}
	off, ok := b.slots[id.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
	}
	return b.emitMapInsertEntry(x.Index, val, got, off)
}

// heapRef records an imm64 site to be resolved to arenaBase+off at link time.
func (b *Builder) heapRef(r Reg, off int) {
	b.hpatches = append(b.hpatches, addrPatch{pos: b.e.imm64Patch(r), roOff: uint64(off)})
}

// emitPrintFloatHelper emits the print_float routine (Phase 150A).
//
// Input: RDI = f64 bit pattern. Output: decimal text + newline to stdout.
// Scratch: 64 bytes at [RSP+0..64); integer digits grow down from
// RSP+64, the 6 fraction bytes sit at [RSP+0..6).
//
// v1 semantics (documented, NOT full %g): finite magnitudes below 2^63
// print with up to 6 fractional digits and trailing fractional zeros
// trimmed ("1" not "1.000000"); NaN/Inf print "[-]nan"/"[-]inf" like the
// C backend. Magnitudes >= 2^63 saturate the truncating convert and are
// a known v1 boundary for 150B review. Shared by all three OS
// containers: output goes through emitWrite/printNewline only, so
// Linux/macOS syscalls and the Win64 WriteFile boundary work unchanged.
func (b *Builder) emitPrintFloatHelper() {
	b.e.Mark("print_float")
	b.e.SubRsp(64)
	b.e.MovRegReg(RAX, RDI)
	b.e.MovRegImm64(RCX, 1<<63)
	b.e.MovRegReg(R11, RAX)
	b.e.AndRegReg(R11, RCX)
	b.e.MovRegImm64(RCX, 0x7FFFFFFFFFFFFFFF)
	b.e.AndRegReg(RAX, RCX)
	b.e.MovRegReg(RCX, RAX)
	b.e.ShrRegImm(RCX, 52)
	b.e.MovRegImm32(R10, 0x7FF)
	b.e.AndRegReg(RCX, R10)
	b.e.CmpRegImm32(RCX, 0x7FF)
	specialLbl := b.fresh("fltsp")
	finiteLbl := b.fresh("fltfin")
	b.e.Jz(specialLbl)
	b.e.Jmp(finiteLbl)
	b.e.Mark(specialLbl)
	b.e.MovRegImm64(R10, 0x000FFFFFFFFFFFFF)
	b.e.AndRegReg(RAX, R10)
	b.e.TestRegReg(RAX, RAX)
	nanLbl := b.fresh("fltnan")
	b.e.Jnz(nanLbl)
	b.e.TestRegReg(R11, R11)
	noSignInf := b.fresh("fltnoinf")
	b.e.Jz(noSignInf)
	b.rodataRef(RSI, "-")
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Mark(noSignInf)
	b.rodataRef(RSI, "inf")
	b.e.MovRegImm32(RDX, 3)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.printNewline()
	b.e.AddRsp(64)
	b.e.Ret()
	b.e.Mark(nanLbl)
	b.e.TestRegReg(R11, R11)
	noSignNan := b.fresh("fltnonan")
	b.e.Jz(noSignNan)
	b.rodataRef(RSI, "-")
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Mark(noSignNan)
	b.rodataRef(RSI, "nan")
	b.e.MovRegImm32(RDX, 3)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.printNewline()
	b.e.AddRsp(64)
	b.e.Ret()
	b.e.Mark(finiteLbl)
	b.e.MovXmmRegGp(XMM0, RAX)
	b.e.Cvttsd2siGpXmm(RCX, XMM0)
	b.e.Cvtsi2sdXmmGp(XMM1, RCX)
	b.e.SubsdXmmXmm(XMM0, XMM1)
	// Both halves must survive the writes below, and neither can stay in a
	// register across one: the integer part lives in RCX and the fraction
	// (bit pattern) needs a staging register, but RCX/RAX/RDX are volatile
	// at the Win64 WriteFile boundary AND at the raw syscall (syscall
	// itself assigns RCX the return RIP), so a "caller-saved" park is not
	// enough on either container. Both are parked in this helper's frame:
	//
	//   rsp+0..5    fraction digit buffer
	//   rsp+8..15   R11 digit-count spill (later, across the "." write)
	//   rsp+16..23  fraction bit pattern
	//   rsp+24..31  integer part
	//   rsp+45..63  integer digit buffer (grows down from rsp+64)
	//
	// The fraction goes through RAX because RAX is dead here: the abs bit
	// pattern was consumed by MovXmmRegGp above, and the int path reloads
	// from rsp+24 rather than from a register. Parking the integer part is
	// what makes negative values correct too -- the sign write below would
	// otherwise clobber RCX before line 2676 reads it.
	b.e.MovGpRegXmm(RAX, XMM0)
	b.e.StoreStack(RAX, 16)
	b.e.StoreStack(RCX, 24)
	b.e.TestRegReg(R11, R11)
	noSign := b.fresh("fltnosign")
	b.e.Jz(noSign)
	b.rodataRef(RSI, "-")
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Mark(noSign)
	// Reload the integer part: RCX did not survive the sign write above
	// (Win64 WriteFile clobbers it, and the Linux/macOS syscall reassigns
	// RCX to the return RIP), so it comes back from its frame slot.
	b.e.LoadStack(RAX, 24)
	b.e.TestRegReg(RAX, RAX)
	intNz := b.fresh("fltintnz")
	intDone := b.fresh("fltintdone")
	b.e.Jnz(intNz)
	b.rodataRef(RSI, "0")
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Jmp(intDone)
	b.e.Mark(intNz)
	b.e.MovRegImm32(R10, 10)
	b.e.LeaRegStack(RSI, 64)
	intLoop := b.fresh("fltintloop")
	b.e.Mark(intLoop)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RDX, '0')
	b.e.DecReg(RSI)
	b.e.StoreMem8(RSI, RDX)
	b.e.TestRegReg(RAX, RAX)
	b.e.Jnz(intLoop)
	b.e.LeaRegStack(RBX, 64)
	b.e.MovRegReg(RDX, RBX)
	b.e.SubRegReg(RDX, RSI)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Mark(intDone)
	// Reload the parked fractional bits into XMM0 (volatile across the
	// kernel32 write above) and scale them to the digit count.
	b.e.LoadStack(RCX, 16)
	b.e.MovXmmRegGp(XMM0, RCX)
	b.e.MovRegImm64(R10, 0x412E848000000000)
	b.e.MovXmmRegGp(XMM1, R10)
	b.e.MulsdXmmXmm(XMM0, XMM1)
	b.e.Cvttsd2siGpXmm(RCX, XMM0)
	b.e.MovRegImm32(R10, 100000)
	b.e.MovRegReg(RAX, RCX)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RAX, '0')
	b.e.StoreMem8Off(RAX, RSP, 0)
	b.e.MovRegReg(RCX, RDX)
	b.e.MovRegImm32(R10, 10000)
	b.e.MovRegReg(RAX, RCX)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RAX, '0')
	b.e.StoreMem8Off(RAX, RSP, 1)
	b.e.MovRegReg(RCX, RDX)
	b.e.MovRegImm32(R10, 1000)
	b.e.MovRegReg(RAX, RCX)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RAX, '0')
	b.e.StoreMem8Off(RAX, RSP, 2)
	b.e.MovRegReg(RCX, RDX)
	b.e.MovRegImm32(R10, 100)
	b.e.MovRegReg(RAX, RCX)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RAX, '0')
	b.e.StoreMem8Off(RAX, RSP, 3)
	b.e.MovRegReg(RCX, RDX)
	b.e.MovRegImm32(R10, 10)
	b.e.MovRegReg(RAX, RCX)
	b.e.Cqo()
	b.e.DivReg(R10)
	b.e.AddRegImm32(RAX, '0')
	b.e.StoreMem8Off(RAX, RSP, 4)
	b.e.AddRegImm32(RDX, '0')
	b.e.StoreMem8Off(RDX, RSP, 5)
	b.e.MovRegImm32(R11, 6)
	b.e.LeaRegStack(RAX, 0)
	trimLoop := b.fresh("flttrim")
	trimDone := b.fresh("flttrimdone")
	b.e.Mark(trimLoop)
	b.e.MovRegReg(RCX, R11)
	b.e.AddRegReg(RAX, RCX)
	b.e.MovzxRegMem8(RCX, RAX, -1)
	b.e.LeaRegStack(RAX, 0)
	b.e.CmpRegImm32(RCX, '0')
	b.e.Jnz(trimDone)
	b.e.DecReg(R11)
	b.e.TestRegReg(R11, R11)
	b.e.Jnz(trimLoop)
	b.e.Mark(trimDone)
	b.e.TestRegReg(R11, R11)
	noFrac := b.fresh("fltnofrac")
	b.e.Jz(noFrac)
	// The digit count lives in R11 across the "." write below, and a
	// Win64 kernel32 call CLOBBERS R11 (caller-saved), so it is spilled to
	// the frame and reloaded. Without this the fraction write uses the
	// clobbered count: on the raw-syscall path R11 happens to survive, so
	// the bug is invisible on Linux, but on Windows the length comes back
	// as whatever WriteFile left behind, the write emits nothing, and every
	// float prints as a bare integer ("1.5" -> "1").
	//
	// Offset 8 is safe in both containers: the fraction digits occupy
	// rsp+0..5, and the Win64 caller shadow reaches only rsp-48..rsp-17.
	b.e.StoreStack(R11, 8)
	b.rodataRef(RSI, ".")
	b.e.MovRegImm32(RDX, 1)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.LeaRegStack(RSI, 0)
	b.e.LoadStack(RDX, 8)
	b.e.MovRegImm32(RDI, 1)
	b.emitWrite()
	b.e.Mark(noFrac)
	b.printNewline()
	b.e.AddRsp(64)
	b.e.Ret()
}

// printNewline emits write(1, "\n", 1) with RDI already holding 1.
func (b *Builder) printNewline() {
	b.rodataRef(RSI, "\n")
	b.e.MovRegImm32(RDX, 1)
	b.emitWrite()
}

func (b *Builder) layout(fd *parser.FuncDecl) error {
	b.slots = map[string]int{}
	b.kinds = map[string]int{}
	b.scanErr = nil
	b.forIdx = map[*parser.ForInStmt]int{}
	b.retRec = map[*parser.ReturnStmt]int{}
	b.recArgArea = map[*parser.StructLiteral]int{}
	b.fname = fd.Name
	// Phase 150B3b: name -> record type, per function (a name is only a
	// record inside the function that binds it).
	b.structNames = map[string]string{}
	next := 0
	for i, p := range fd.Params {
		// Phase 148: string parameters occupy two slots (ptr+len).
		// Phase 150A: array parameters occupy two slots (ptr+len) as
		// well, but no annotation syntax names them yet ΓÇö a body that
		// indexes a parameter is a loud K145 (150B work).
		b.slots[p] = next
		b.kinds[p] = b.paramKind(fd, i)
		// Phase 150B3b: a record parameter's type is available to field
		// accesses in the body through the same name -> type map a literal
		// binding uses, so fieldOf needs only one lookup path.
		if t := b.paramKind(fd, i); t == KindStruct {
			if tn := b.structParam[fd.Name+"."+p]; tn != "" {
				b.structNames[p] = tn
			}
		}
		next += 8 * kindUnits(b.kinds[p])
	}
	next = b.scanLets(fd.Body, next)
	if b.scanErr != nil {
		return b.scanErr
	}
	// Phase 150C: register allocation runs here, once the kinds of every
	// local are known (the liveness walk is kind-filtered) and before any
	// emission, so the prologue, the body and the epilogue all agree on
	// one allocation. A function that does not qualify leaves regOf empty
	// and regsUsed nil, and every access below falls back to the frame
	// slot -- which is why the pre-150C images stay byte-identical.
	b.planRegs(fd)
	// Phase 150B3b: a record literal passed straight to a call
	// (`f(P { x: 1 })`) has no `let` of its own, so reserve a field area per
	// such call site. Keyed by the call node, and reserved in a fixed walk
	// order, so layout and emission agree on the offsets.
	next = b.scanRecArgAreas(fd.Body, next)
	// Phase 147: binary-operand scratch stack (see maxBinDepth). rsp never
	// moves during expression evaluation, so slot addresses stay stable.
	b.binTemp = next
	next += 8 * maxBinDepth
	// Phase 150B: string staging (concat operands, string-comparison
	// operands), five 8-byte units per nesting level (see emitStrConcat).
	// Reserved only when the program has a string operation that needs it, so
	// a program that does not keeps its exact increment-149 frame shape (and
	// therefore its exact bytes). The decision is program-wide and taken
	// once in a pre-pass, so layout and emission can never disagree.
	if b.usesConcat || b.usesStrEq || b.usesStrSlice || b.usesPush || b.usesStrField {
		b.strTemp = next
		next += 8 * 5 * maxBinDepth
	}
	// Phase 150C: one frame unit to carry a map key across the evaluation of
	// its value (see mapStage). Conditional for the same reason strTemp is:
	// a program with no map must keep its exact frame, and so its exact bytes.
	if b.usesMap {
		b.mapStage = next
		next += 8
	}
	// Phase 152-B1: one five-unit staging area for a string-codec call site
	// (arg ptr, arg len, file ptr, file len, line). Conditional for the same
	// reason strTemp and mapStage are: a program with no codec call must keep
	// its exact frame, and therefore its exact bytes.
	if b.stringCodecSites > 0 {
		b.codecTemp = next
		next += 8 * 5
	}
	// Phase 148: caller-frame extras area for argument units past the six
	// register units (sized by the hungriest call site in this function).
	maxExtra := b.scanMaxExtras(fd.Body)
	b.extrasBase = next
	next += maxExtra * 8
	// Phase 149: Win64 calls fault on misaligned stacks, so the frame
	// is rounded to 16 on Windows (extras sizing can otherwise leave it
	// 8-mod-16; Linux never noticed because syscalls don't care, and its
	// images stay byte-frozen by gating this to Windows).
	if b.goos == OSWindows && next%16 != 0 {
		next += 8
	}
	b.frame = next + argSpillBytes
	return nil
}

// scanMaxExtras returns the largest extras-unit count of any call in a
// statement list: total caller-side 8-byte units (int 1, string 2) minus
// the six register units, floored at 0. It walks every expression
// position so nested calls size the area too; unknown callees are
// ignored here (emission rejects them loudly).
func (b *Builder) scanMaxExtras(stmts []parser.Node) int {
	max := 0
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		switch x := n.(type) {
		case *parser.CallExpr:
			units := 0
			for _, a := range x.Args {
				// A record argument is ONE unit (its address); a string is
				// two (ptr+len). Everything else is one. Sizing a record as
				// two would over-reserve the extras area, which is harmless
				// for correctness but grows every frame that passes a
				// record, so it is sized exactly.
				if k, err := b.exprKind(a); err == nil && k == KindString {
					units += 2
				} else {
					units++
				}
			}
			if e := units - len(argRegs); e > max {
				max = e
			}
			for _, a := range x.Args {
				walkExpr(a)
			}
		case *parser.IndirectCallExpr:
			for _, a := range x.Args {
				walkExpr(a)
			}
			walkExpr(x.Target)
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.ArrayLiteral:
			for _, e := range x.Elements {
				walkExpr(e)
			}
		case *parser.StructLiteral:
			for _, f := range x.Fields {
				walkExpr(f)
			}
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch n := s.(type) {
			case *parser.VarDeclStmt:
				if n.Value != nil {
					walkExpr(n.Value)
				}
			case *parser.ReturnStmt:
				if n.Value != nil {
					walkExpr(n.Value)
				}
			case *parser.ExprStmt:
				walkExpr(n.Expression)
			case *parser.PrintStmt:
				walkExpr(n.Value)
			case *parser.IfStmt:
				walkExpr(n.Condition)
				walkStmts(n.Consequence)
				walkStmts(n.Alternative)
			case *parser.WhileStmt:
				walkExpr(n.Condition)
				walkStmts(n.Body)
			case *parser.ForStmt:
				if n.Init != nil {
					walkStmts([]parser.Node{n.Init})
				}
				if n.Condition != nil {
					walkExpr(n.Condition)
				}
				if n.Post != nil {
					post := n.Post
					if be, ok := post.(*parser.BinaryExpr); ok && be.Operator == "=" {
						post = &parser.ExprStmt{Expression: be, Line: be.Line}
					}
					walkStmts([]parser.Node{post})
				}
				walkStmts(n.Body)
			case *parser.ForInStmt:
				walkExpr(n.Iter)
				walkStmts(n.Body)
			case *parser.BlockStmt:
				walkStmts(n.Statements)
			}
		}
	}
	walkStmts(stmts)
	return max
}

// into control-flow bodies and C-for initializers (Phase 148: loop bodies
// may declare variables; slots are function-wide, first declaration wins
// a slot and shadowing writes through ΓÇö v1 semantics, documented). The
// first isStringExpr failure is recorded and returned by layout; emission
// re-validates every node anyway, so the diagnostic is identical.
func (b *Builder) scanLets(stmts []parser.Node, next int) int {
	for _, s := range stmts {
		switch n := s.(type) {
		case *parser.VarDeclStmt:
			if _, seen := b.slots[n.Name]; seen {
				continue
			}
			off := next
			next += 8
			k, err := b.exprKind(n.Value)
			if err != nil {
				if b.scanErr == nil {
					b.scanErr = err
				}
				return next
			}
			// Phase 150B3b: a record bound from a record-returning call or
			// forwarded from another record has no area of its own, but its
			// TYPE still has to be known so `p.x` resolves a layout. The
			// initializer is resolved here because exprKind has already
			// proved the kind.
			if k == KindStruct {
				if t := b.structOfExpr(b.fname, n.Value); t != "" {
					b.structNames[n.Name] = t
				}
			}
			if kindUnits(k) == 2 {
				next += 8
			}
			if k == KindArray {
				// Phase 150A: array element storage lives in the frame
				// right after the (ptr,len) header, so every array has
				// a fixed compile-time footprint: header + N int slots.
				// Only int-element literals lower in 150A (see exprKind).
				if lit, ok := n.Value.(*parser.ArrayLiteral); ok {
					next += 8 * len(lit.Elements)
				}
			}
			if k == KindStruct {
				// Phase 150B3b: a record is ONE unit (its address) plus the
				// field area it owns. The area is reserved in the frame
				// immediately after the slot, so a field access is a
				// constant-displacement load/store and no allocation ever
				// happens. That is what keeps a struct program out of the
				// heap arena entirely -- and therefore byte-identical to
				// every pre-150B3b image.
				if lit, ok := n.Value.(*parser.StructLiteral); ok {
					si, known := b.structs[lit.TypeName]
					if !known {
						b.scanErr = fmt.Errorf("error[K145]: unknown struct type '%s'", lit.TypeName)
						return next
					}
					b.structNames[n.Name] = lit.TypeName
					next += si.size
				}
				// A record-returning CALL owns no area of its own: the
				// callee built the record (in its own frame, or it is a
				// forwarded record), and the binding is just the returned
				// address. That is the same reason a literal below a call
				// needs no extra storage.
			}
			b.slots[n.Name] = off
			b.kinds[n.Name] = k
		case *parser.ReturnStmt:
			// Phase 150B3b: a RETURNED record literal is built in this
			// frame, so it needs a field area exactly like a `let` binding --
			// there is no name to key a slot by, so the area is recorded
			// against the return node itself.
			if lit, ok := n.Value.(*parser.StructLiteral); ok {
				if si, known := b.structs[lit.TypeName]; known {
					b.retRec[n] = next
					next += si.size
				} else if b.scanErr == nil {
					b.scanErr = fmt.Errorf("error[K145]: unknown struct type '%s'", lit.TypeName)
					return next
				}
			}
		case *parser.IfStmt:
			next = b.scanLets(n.Consequence, next)
			next = b.scanLets(n.Alternative, next)
		case *parser.WhileStmt:
			next = b.scanLets(n.Body, next)
		case *parser.ForStmt:
			if n.Init != nil {
				next = b.scanLets([]parser.Node{n.Init}, next)
			}
			next = b.scanLets(n.Body, next)
		case *parser.ForInStmt:
			// Phase 150A: the loop variable owns a plain int slot and
			// the hidden index owns 8 bytes reserved after it, so every
			// loop ΓÇö including a nested one ΓÇö gets its own pair. Keying
			// the index by the statement node (not a shared name) is
			// what keeps nesting correct: one shared slot would let the
			// inner loop resume its parent with the inner counter.
			// Registration runs before the body scan so the body can
			// read the variable. Other slot names are function-wide with
			// first-declaration-wins, so shadowing writes through ΓÇö the
			// documented v1 semantics.
			if n.KeyName == "" && n.VarName != "" {
				if _, seen := b.slots[n.VarName]; !seen {
					b.slots[n.VarName] = next
					b.kinds[n.VarName] = KindInt
					next += 8
				}
				b.forIdx[n] = next
				next += 8
			}
			next = b.scanLets(n.Body, next)
		case *parser.BlockStmt:
			next = b.scanLets(n.Statements, next)
		}
	}
	return next
}

// scanRecArgAreas reserves a field area for every record literal passed
// directly as a call argument (Phase 150B3b).
//
// A record is passed BY ADDRESS, so a temporary record needs storage that
// outlives the call. The arena cannot serve here: its compile-time bound only
// accounts for string concatenations and pushes, so allocating a record from
// it would break the exhaustion proof. The frame is the right owner, exactly
// as it is for a `let`-bound record -- the area is reserved once per call site
// and reused if the call is reached again (a loop), which is correct because
// the callee only ever reads or writes the fields within the call.
func (b *Builder) scanRecArgAreas(stmts []parser.Node, next int) int {
	// Collect the literals FIRST, then allocate, so the offsets follow a
	// single deterministic order that emission reproduces exactly.
	var sites []*parser.StructLiteral
	seen := map[*parser.StructLiteral]bool{}
	var walkExpr func(n parser.Node)
	walkExpr = func(n parser.Node) {
		if n == nil {
			return
		}
		switch x := n.(type) {
		case *parser.StructLiteral:
			// Only a literal in ARGUMENT position needs an area; one bound
			// by `let` or returned is already reserved elsewhere. The
			// distinction is made by the call-site walk below, which is why
			// this case only records and never allocates.
			return
		case *parser.CallExpr:
			for _, a := range x.Args {
				if lit, ok := a.(*parser.StructLiteral); ok {
					if _, known := b.structs[lit.TypeName]; known && !seen[lit] {
						seen[lit] = true
						sites = append(sites, lit)
					}
				}
				walkExpr(a)
			}
		case *parser.BinaryExpr:
			walkExpr(x.Left)
			walkExpr(x.Right)
		case *parser.UnaryExpr:
			walkExpr(x.Operand)
		case *parser.IndexExpr:
			walkExpr(x.Left)
			walkExpr(x.Index)
		case *parser.DotExpr:
			walkExpr(x.Left)
		}
	}
	var walkStmts func(stmts []parser.Node)
	walkStmts = func(stmts []parser.Node) {
		for _, s := range stmts {
			switch x := s.(type) {
			case *parser.VarDeclStmt:
				walkExpr(x.Value)
			case *parser.PrintStmt:
				walkExpr(x.Value)
			case *parser.ExprStmt:
				walkExpr(x.Expression)
			case *parser.ReturnStmt:
				walkExpr(x.Value)
			case *parser.IfStmt:
				walkExpr(x.Condition)
				walkStmts(x.Consequence)
				walkStmts(x.Alternative)
			case *parser.WhileStmt:
				walkExpr(x.Condition)
				walkStmts(x.Body)
			case *parser.ForStmt:
				walkExpr(x.Condition)
				walkExpr(x.Init)
				walkExpr(x.Post)
				walkStmts(x.Body)
			case *parser.ForInStmt:
				walkExpr(x.Iter)
				walkStmts(x.Body)
			case *parser.BlockStmt:
				walkStmts(x.Statements)
			}
		}
	}
	walkStmts(stmts)
	for _, lit := range sites {
		si, known := b.structs[lit.TypeName]
		if !known {
			continue
		}
		b.recArgArea[lit] = next
		next += si.size
	}
	return next
}

func (b *Builder) emitFunc(fd *parser.FuncDecl) error {
	// Phase 148: main takes no arguments on the native target (there is
	// no argv protocol in v1; _start invokes it bare).
	if fd.Name == "main" && len(fd.Params) > 0 {
		return fmt.Errorf("error[K145]: 'main' takes no arguments on the native target")
	}
	name := "fn_" + fd.Name
	if fd.Name == "main" {
		name = "karkain_main"
	}
	b.e.Mark(name)
	if err := b.layout(fd); err != nil {
		return err
	}
	// Phase 150C: save the callee-saved registers this function's
	// allocation claimed. Pushed BEFORE the frame is taken so the frame
	// displacements below stay rsp-relative and unchanged, and popped in
	// exact reverse order after the frame is released. regsUsed is in
	// allocRegs order, so this sequence is a pure function of the
	// allocation. A function that did not qualify has an empty list and
	// emits nothing here -- its prologue is byte-for-byte pre-150C.
	for _, reg := range b.regsUsed {
		b.e.PushReg(reg)
	}
	if b.frame > 0 {
		b.e.SubRsp(b.frame)
	}
	// Home the parameters under the native ABI (Phase 148): the first
	// six 8-byte units arrive in RDI,RSI,RDX,RCX,R8,R9 (a string takes
	// two units); further units arrive in the caller-frame extras array
	// addressed by R10. R10 dies at the first call, so stack homing runs
	// here at entry, before anything else.
	unit := 0
	for _, p := range fd.Params {
		units := kindUnits(b.kinds[p])
		for k := 0; k < units; k++ {
			if unit < len(argRegs) {
				b.e.StoreStack(argRegs[unit], b.slots[p]+k*8)
			} else {
				b.e.LoadBaseOff(RAX, R10, (unit-len(argRegs))*8)
				b.e.StoreStack(RAX, b.slots[p]+k*8)
			}
			unit++
		}
	}
	returned := false
	for _, s := range fd.Body {
		done, err := b.emitStmt(s, fd.Name)
		if err != nil {
			return err
		}
		if done {
			returned = true
		}
	}
	if !returned {
		b.e.XorRegReg(RAX)
	}
	b.e.Mark(name + "$ret")
	if b.frame > 0 {
		b.e.AddRsp(b.frame)
	}
	// Phase 150C: restore the callee-saved registers, reverse order.
	for i := len(b.regsUsed) - 1; i >= 0; i-- {
		b.e.PopReg(b.regsUsed[i])
	}
	b.e.Ret()
	return nil
}

// emitStmt lowers one statement. It returns done=true for a mid-body
// `return` (the caller records it so a missing trailing return still
// yields 0). Phase 148: factored from emitFunc so loop and branch bodies
// reuse the exact straight-line paths (byte-identical for straight-line
// programs by construction).
func (b *Builder) emitStmt(s parser.Node, fname string) (bool, error) {
	switch n := s.(type) {
	case *parser.VarDeclStmt:
		if err := b.emitLet(n); err != nil {
			return false, err
		}
		return false, nil
	case *parser.PrintStmt:
		if err := b.emitPrint(n); err != nil {
			return false, err
		}
		return false, nil
	case *parser.ReturnStmt:
		if err := b.emitReturn(n, fname == "main"); err != nil {
			return false, err
		}
		name := "fn_" + fname
		if fname == "main" {
			name = "karkain_main"
		}
		b.e.Jmp(name + "$ret")
		return true, nil
	case *parser.ExprStmt:
		if err := b.emitExprStmt(n); err != nil {
			return false, err
		}
		return false, nil
	case *parser.IfStmt:
		return false, b.emitIf(n, fname)
	case *parser.WhileStmt:
		return false, b.emitWhile(n, fname)
	case *parser.ForStmt:
		return false, b.emitFor(n, fname)
	case *parser.BreakStmt:
		if len(b.loops) == 0 {
			return false, fmt.Errorf("error[K145]: break outside of a loop")
		}
		b.e.Jmp(b.loops[len(b.loops)-1].brk)
		return false, nil
	case *parser.ContinueStmt:
		if len(b.loops) == 0 {
			return false, fmt.Errorf("error[K145]: continue outside of a loop")
		}
		b.e.Jmp(b.loops[len(b.loops)-1].cont)
		return false, nil
	case *parser.ForInStmt:
		return false, b.emitForIn(n, fname)
	default:
		return false, fmt.Errorf("error[K145]: unsupported statement %T in '%s'", s, fname)
	}
}

// emitExprStmt lowers an expression statement: plain value expressions
// evaluate and discard, while `x = <int>` reassigns a slot variable
// (Phase 148: loop counters need reassignment; strings are immutable
// through this form ΓÇö declare a fresh variable instead).
func (b *Builder) emitExprStmt(n *parser.ExprStmt) error {
	if be, ok := n.Expression.(*parser.BinaryExpr); ok && be.Operator == "=" {
		// Phase 150B3b: `rec.field = value` is an assignment through the
		// record address, which is a store rather than a slot write. It is
		// dispatched first because a DotExpr target can never be a plain
		// variable, so the two paths cannot be confused.
		if dot, ok := be.Left.(*parser.DotExpr); ok {
			return b.emitFieldWrite(dot, be.Right)
		}
		// Phase 150B3c: `m[k] = v` inserts a map entry. A plain variable
		// target is handled below; an index target is a map write.
		if ix, ok := be.Left.(*parser.IndexExpr); ok {
			if id, ok := ix.Left.(*parser.Identifier); ok && b.kinds[id.Name] == KindMap {
				return b.emitMapInsert(ix, be.Right)
			}
		}
		id, ok := be.Left.(*parser.Identifier)
		if !ok {
			return fmt.Errorf("error[K145]: assignment target must be a variable or a record field")
		}
		off, ok := b.slots[id.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
		}
		if b.kinds[id.Name] == KindArray {
			return fmt.Errorf("error[K145]: cannot reassign %s '%s' (declare a fresh variable)", kindName(b.kinds[id.Name]), id.Name)
		}
		// v1.2.9: strings are reassignable on the native target. The RHS is
		// evaluated as a string (RDI, RSI) and stored into the two-slot
		// (ptr, len) header, exactly like a `let` binding. This is required
		// for std.string helpers such as str_to_upper, which build their
		// result by repeated concatenation.
		if b.kinds[id.Name] == KindString {
			rk, err := b.exprKind(be.Right)
			if err != nil {
				return err
			}
			if rk != KindString {
				return fmt.Errorf("error[K145]: cannot assign a %s to string variable '%s'", kindName(rk), id.Name)
			}
			if err := b.emitStr(be.Right, 0); err != nil {
				return err
			}
			b.e.StoreStack(RDI, off)
			b.e.StoreStack(RSI, off+8)
			return nil
		}
		rk, err := b.exprKind(be.Right)
		if err != nil {
			return err
		}
		if rk != b.kinds[id.Name] {
			return fmt.Errorf("error[K145]: cannot assign a %s to %s variable '%s'", kindName(rk), kindName(b.kinds[id.Name]), id.Name)
		}
		if err := b.emitExpr(be.Right, 0); err != nil {
			return err
		}
		// Phase 150C: same rule as a `let` binding -- an allocated int
		// local is reassigned in its register, everything else is stored
		// to the frame slot.
		if reg, ok := b.regOfFor(id.Name); ok {
			b.e.MovRegReg(reg, RAX)
			return nil
		}
		b.e.StoreStack(RAX, off)
		return nil
	}
	return b.emitExpr(n.Expression, 0)
}

// emitCond evaluates an int or float comparison and jumps to falseLabel when
// it does NOT hold. Only `== != < <= > >=` over int or float expressions
// lower in v1 (operands reuse the depth-indexed scratch evaluator, so rsp
// stays put); anything else is a loud K145, never a miscompiled truthiness
// test.
// emitStrEqCond lowers `a == b` / `a != b` over two strings by comparing
// bytes, and jumps to falseLabel when the comparison does not hold.
//
// Length first (a different length is decisively unequal, with no byte
// reads at all), then a byte loop. Both operands stage through the concat
// scratch area so the second evaluation cannot disturb the first, and rsp
// never moves. RDX and R8 die; no other scratch is touched.
func (b *Builder) emitStrEqCond(be *parser.BinaryExpr, falseLabel string) error {
	lk, err := b.exprKind(be.Left)
	if err != nil {
		return err
	}
	if lk != KindString {
		return fmt.Errorf("error[K145]: %s operand in string comparison (no implicit conversion)", kindName(lk))
	}
	rk, err := b.exprKind(be.Right)
	if err != nil {
		return err
	}
	if rk != KindString {
		return fmt.Errorf("error[K145]: %s operand in string comparison (no implicit conversion)", kindName(rk))
	}
	base := b.strTemp
	if err := b.emitStr(be.Left, 0); err != nil {
		return err
	}
	b.e.StoreStack(RDI, base)
	b.e.StoreStack(RSI, base+8)
	if err := b.emitStr(be.Right, 0); err != nil {
		return err
	}
	b.e.StoreStack(RDI, base+16)
	b.e.StoreStack(RSI, base+24)
	neLbl := b.fresh("streq$ne")
	eqLbl := b.fresh("streq$eq")
	// pastEqLbl is the end of the comparison, reached by the TRUE path of
	// either operator. `!=` jumps here from the not-equal block so it
	// skips the equal block's own false jump.
	pastEqLbl := b.fresh("streq$end")
	// Unequal lengths decide it immediately.
	b.e.LoadStack(RAX, base+8)
	b.e.CmpRegReg(RAX, RSI) // RSI still holds the right length
	b.e.Jnz(neLbl)
	// Byte loop: compare one byte at a time through the scaled 8-bit loads.
	b.e.LoadStack(R8, base)    // left ptr
	b.e.LoadStack(R9, base+16) // right ptr
	b.e.MovRegReg(RCX, RAX)    // count
	b.e.XorRegReg(RDX)
	loopLbl := b.fresh("streq$loop")
	b.e.Mark(loopLbl)
	b.e.CmpRegReg(RDX, RCX)
	b.e.Jae(eqLbl)
	b.e.LoadScaled8(R10, R8, RDX, 1, 0)
	b.e.LoadScaled8(R11, R9, RDX, 1, 0)
	b.e.CmpRegReg(R10, R11)
	b.e.Jnz(neLbl)
	b.e.IncReg(RDX)
	b.e.Jmp(loopLbl)
	// Two outcomes, and the operator only decides which one continues into
	// the then-branch. Falling through is "condition holds"; the caller
	// emits the falseLabel immediately after this returns, so the false side
	// is always the explicit jump and the true side is the fall-through.
	b.e.Mark(neLbl)
	if be.Operator == "==" {
		b.e.Jmp(falseLabel)
	} else {
		// `!=` holds when the strings differ: jump past the equal block so
		// this path falls through as the true branch. Without this it falls
		// into the equal block and lands on that block's own false jump,
		// which makes `!=` behave exactly like `==`.
		b.e.Jmp(pastEqLbl)
	}
	b.e.Mark(eqLbl)
	if be.Operator == "!=" {
		b.e.Jmp(falseLabel)
	}
	b.e.Mark(pastEqLbl)
	return nil
}

func (b *Builder) emitCond(cond parser.Node, falseLabel string) error {
	be, ok := cond.(*parser.BinaryExpr)
	if !ok {
		return fmt.Errorf("error[K145]: condition must be a comparison (==, !=, <, <=, >, >=) over ints or floats")
	}
	switch be.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
	default:
		return fmt.Errorf("error[K145]: condition must be a comparison (==, !=, <, <=, >, >=) over ints or floats, found '%s'", be.Operator)
	}
	if isStr, err := b.isStringExpr(be.Left); err != nil {
		return err
	} else if isStr {
		// Phase 150B: strings compare by content. Only equality and
		// inequality exist in v1 ΓÇö ordering needs a lexicographic helper
		// that lands with the map work, and a loud refusal is better than
		// a silent pointer comparison.
		if be.Operator != "==" && be.Operator != "!=" {
			return fmt.Errorf("error[K145]: string ordering ('%s') is not supported; == and != compare content", be.Operator)
		}
		return b.emitStrEqCond(be, falseLabel)
	}
	if isStr, err := b.isStringExpr(be.Right); err != nil {
		return err
	} else if isStr {
		// Either side being a string makes this a string comparison; the
		// handler names whichever operand is not one.
		if be.Operator != "==" && be.Operator != "!=" {
			return fmt.Errorf("error[K145]: string ordering ('%s') is not supported; == and != compare content", be.Operator)
		}
		return b.emitStrEqCond(be, falseLabel)
	}
	lk, err := b.exprKind(be.Left)
	if err != nil {
		return err
	}
	rk, err := b.exprKind(be.Right)
	if err != nil {
		return err
	}
	// Phase 150A: a float operand must not reach CmpRegReg, which would
	// compare the IEEE-754 bit patterns as integers (every positive float
	// is "greater" than every other). Float relations use ucomisd instead.
	if lk == KindFloat || rk == KindFloat {
		if lk != rk {
			return fmt.Errorf("error[K145]: mixed %s and %s in comparison (no implicit numeric conversion)", kindName(lk), kindName(rk))
		}
		return b.emitFloatCond(be, falseLabel)
	}
	var jump func(string)
	switch be.Operator {
	case "==":
		jump = b.e.Jnz
	case "!=":
		jump = b.e.Jz
	case "<":
		jump = b.e.Jge
	case "<=":
		jump = b.e.Jg
	case ">":
		jump = b.e.Jle
	case ">=":
		jump = b.e.Jl
	}
	if err := b.emitExpr(be.Left, 1); err != nil {
		return err
	}
	b.e.StoreStack(RAX, b.binTemp)
	if err := b.emitExpr(be.Right, 1); err != nil {
		return err
	}
	b.e.MovRegReg(RCX, RAX)
	b.e.LoadStack(RAX, b.binTemp)
	b.e.CmpRegReg(RAX, RCX)
	jump(falseLabel)
	return nil
}

// emitFloatCond lowers a float64 relation, jumping to falseLabel when it does
// NOT hold. ucomisd is unordered-aware: it sets CF=ZF=PF=1 when either
// operand is NaN, so every ordered form below reports a NaN relation as
// false ΓÇö which is what C's `<` does and what pkg/codegen's binary_op
// computes (`l < r` on NaN is false). The 150A surface cannot produce NaN
// (division by zero yields 0.0, not an infinity), so this is a defined
// answer rather than an accidental one.
//
// `<` and `<=` compare the operands swapped: `a < b` is `b > a`, and the
// CF=1-on-unordered property of ucomisd then makes the "jump if not above"
// forms fall out directly with no extra NaN test.
func (b *Builder) emitFloatCond(be *parser.BinaryExpr, falseLabel string) error {
	if err := b.emitFloat(be.Left, 1); err != nil {
		return err
	}
	b.e.StoreStack(RAX, b.binTemp)
	if err := b.emitFloat(be.Right, 1); err != nil {
		return err
	}
	b.e.MovXmmRegGp(XMM1, RAX) // right -> xmm1
	b.e.LoadStack(RAX, b.binTemp)
	b.e.MovXmmRegGp(XMM0, RAX) // left -> xmm0
	switch be.Operator {
	case "==":
		// holds iff ordered and bit-equal: JP catches unordered (PF=1),
		// JNZ catches not-equal (ZF=0). pkg/codegen compares floats with
		// `l == r`, so this is exact equality, not the 1e-9 epsilon that
		// values_equal uses for assert-style comparisons.
		b.e.UcomisdXmmXmm(XMM0, XMM1)
		b.e.Jp(falseLabel)
		b.e.Jnz(falseLabel)
	case "!=":
		// holds iff unordered or not-equal; both need an explicit branch
		// because neither JNZ nor JZ alone can express "or unordered".
		hold := b.fresh("fne")
		b.e.UcomisdXmmXmm(XMM0, XMM1)
		b.e.Jp(hold)
		b.e.Jnz(hold)
		b.e.Jmp(falseLabel)
		b.e.Mark(hold)
	case "<":
		b.e.UcomisdXmmXmm(XMM1, XMM0)
		b.e.Jbe(falseLabel)
	case "<=":
		b.e.UcomisdXmmXmm(XMM1, XMM0)
		b.e.Jb(falseLabel)
	case ">":
		b.e.UcomisdXmmXmm(XMM0, XMM1)
		b.e.Jbe(falseLabel)
	case ">=":
		b.e.UcomisdXmmXmm(XMM0, XMM1)
		b.e.Jb(falseLabel)
	}
	return nil
}

func (b *Builder) emitStmts(stmts []parser.Node, fname string) error {
	for _, s := range stmts {
		if _, err := b.emitStmt(s, fname); err != nil {
			return err
		}
	}
	return nil
}

// emitIf lowers `if cond { consequence } else { alternative }`.
func (b *Builder) emitIf(n *parser.IfStmt, fname string) error {
	elseLabel := b.fresh("ifelse")
	endLabel := b.fresh("ifend")
	if err := b.emitCond(n.Condition, elseLabel); err != nil {
		return err
	}
	if err := b.emitStmts(n.Consequence, fname); err != nil {
		return err
	}
	b.e.Jmp(endLabel)
	b.e.Mark(elseLabel)
	if err := b.emitStmts(n.Alternative, fname); err != nil {
		return err
	}
	b.e.Mark(endLabel)
	return nil
}

// emitWhile lowers `while cond { body }`.
func (b *Builder) emitWhile(n *parser.WhileStmt, fname string) error {
	loopLabel := b.fresh("while")
	endLabel := b.fresh("whileend")
	b.e.Mark(loopLabel)
	b.loops = append(b.loops, loopTgt{brk: endLabel, cont: loopLabel})
	if err := b.emitCond(n.Condition, endLabel); err != nil {
		b.loops = b.loops[:len(b.loops)-1]
		return err
	}
	if err := b.emitStmts(n.Body, fname); err != nil {
		b.loops = b.loops[:len(b.loops)-1]
		return err
	}
	b.loops = b.loops[:len(b.loops)-1]
	b.e.Jmp(loopLabel)
	b.e.Mark(endLabel)
	return nil
}

// emitFor lowers C-style `for (init; cond; post) { body }`. A nil
// condition means always-true; init/post are arbitrary statements
// (typically `let` and reassignment) emitted inline.
func (b *Builder) emitFor(n *parser.ForStmt, fname string) error {
	if n.Init != nil {
		if _, err := b.emitStmt(n.Init, fname); err != nil {
			return err
		}
	}
	loopLabel := b.fresh("for")
	postLabel := b.fresh("forpost")
	endLabel := b.fresh("forend")
	b.e.Mark(loopLabel)
	b.loops = append(b.loops, loopTgt{brk: endLabel, cont: postLabel})
	if n.Condition != nil {
		if err := b.emitCond(n.Condition, endLabel); err != nil {
			b.loops = b.loops[:len(b.loops)-1]
			return err
		}
	}
	if err := b.emitStmts(n.Body, fname); err != nil {
		b.loops = b.loops[:len(b.loops)-1]
		return err
	}
	b.e.Mark(postLabel)
	if n.Post != nil {
		// The parser reads the post clause as a bare expression, so a
		// `i = i + 1` post arrives as BinaryExpr("="), not an ExprStmt ΓÇö
		// wrap it so the assignment path handles it identically.
		post := n.Post
		if be, ok := post.(*parser.BinaryExpr); ok && be.Operator == "=" {
			post = &parser.ExprStmt{Expression: be, Line: be.Line}
		}
		if _, err := b.emitStmt(post, fname); err != nil {
			b.loops = b.loops[:len(b.loops)-1]
			return err
		}
	}
	b.loops = b.loops[:len(b.loops)-1]
	b.e.Jmp(loopLabel)
	b.e.Mark(endLabel)
	return nil
}

func (b *Builder) argTemp(i int) int {
	return b.frame - argSpillBytes + i*16
}

func (b *Builder) emitLet(n *parser.VarDeclStmt) error {
	isStr, err := b.isStringExpr(n.Value)
	if err != nil {
		return err
	}
	off := b.slots[n.Name]
	if isStr {
		if err := b.emitStr(n.Value, 0); err != nil {
			return err
		}
		b.e.StoreStack(RDI, off)
		b.e.StoreStack(RSI, off+8)
		return nil
	}
	if b.kinds[n.Name] == KindStringArray {
		// v1.2.9: a string-array binding (e.g. let parts = split(...)).
		// split() leaves (RDI=ptr, RSI=count); store both units.
		if err := b.emitExpr(n.Value, 0); err != nil {
			return err
		}
		b.e.StoreStack(RDI, off)
		b.e.StoreStack(RSI, off+8)
		return nil
	}
	if b.kinds[n.Name] == KindArray {
		// Phase 150A/150B: an array binding is either a literal (elements
		// materialized in the frame, emitArrayValue) or a push (a fresh array
		// allocated in the arena, emitPush). Both write the same two-slot
		// (base, len) header, so indexing, len and for-in work unchanged
		// over a pushed array.
		switch av := n.Value.(type) {
		case *parser.ArrayLiteral:
			return b.emitArrayValue(n.Name, av)
		case *parser.CallExpr:
			return b.emitPush(n.Name, av)
		default:
			return fmt.Errorf("error[K145]: array value must be a literal or a push() on the native target (got %T)", n.Value)
		}
	}
	if b.kinds[n.Name] == KindMap {
		// Phase 150B3c: a map binding allocates its header plus entry area
		// in the arena and stores the ADDRESS in the slot, exactly like a
		// record stores its field-area address.
		lit, ok := n.Value.(*parser.MapLiteral)
		if !ok {
			return fmt.Errorf("error[K145]: map value must be a map literal on the native target (got %T)", n.Value)
		}
		return b.emitMapLiteral(n.Name, lit)
	}
	if b.kinds[n.Name] == KindStruct {
		// Phase 150B3b: a record binding materializes the literal's field area
		// in this frame and stores its address in the slot. A record-returning
		// call binds the returned address instead, so a `let` of one is a
		// plain load with no area of its own.
		switch sv := n.Value.(type) {
		case *parser.StructLiteral:
			return b.emitStructValue(n.Name, sv)
		default:
			if err := b.emitExpr(n.Value, 0); err != nil {
				return err
			}
			b.e.StoreStack(RAX, off)
			return nil
		}
	}
	if err := b.emitExpr(n.Value, 0); err != nil {
		return err
	}
	// Phase 150C: an int local the allocator claimed is written in place,
	// so the value never reaches memory at all. A spilled local (or any
	// other kind) keeps the pre-150C frame store.
	if reg, ok := b.regOfFor(n.Name); ok {
		b.e.MovRegReg(reg, RAX)
		return nil
	}
	b.e.StoreStack(RAX, off)
	return nil
}

// emitForInMap lowers `for k in m { body }` over a map (Phase 150B3c),
// binding each KEY in turn.
//
// The loop reads the entry count from the header on every iteration rather
// than caching it, so a body that inserts (refused in a loop) or that reads
// other keys still sees a consistent state. The hidden index slot is the same
// per-node slot the array for-in uses, so nesting works identically.
func (b *Builder) emitForInMap(n *parser.ForInStmt, base *parser.Identifier, fname string) error {
	off, ok := b.slots[base.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", base.Name)
	}
	eoff, ok := b.forIdx[n]
	if !ok {
		return fmt.Errorf("error[K145]: for-in index slot missing (layout bug)")
	}
	voff, ok := b.slots[n.VarName]
	if !ok {
		return fmt.Errorf("error[K145]: for-in variable '%s' has no slot (layout bug)", n.VarName)
	}
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, eoff)
	loopLbl := b.fresh("formap")
	endLbl := b.fresh("formap$end")
	contLbl := b.fresh("formap$cont")
	b.e.Mark(loopLbl)
	b.e.LoadStack(RCX, eoff)
	// R8 = map address; count is its first unit.
	b.e.LoadStack(R8, off)
	b.e.LoadBaseOff(R9, R8, mapCountOff)
	// Exit when i >= count.
	b.e.CmpRegReg(RCX, R9)
	b.e.Jge(endLbl)
	b.loops = append(b.loops, loopTgt{brk: endLbl, cont: contLbl})
	// key = entry[i].key
	b.e.MovRegReg(RAX, RCX)
	b.e.ShlRegImm(RAX, mapEntryShift)
	b.e.AddRegReg(RAX, R8)
	b.e.AddRegImm32(RAX, mapHeaderBytes)
	b.e.LoadBaseOff(RAX, RAX, mapKeyOff)
	b.e.StoreStack(RAX, voff)
	if err := b.emitStmts(n.Body, fname); err != nil {
		b.loops = b.loops[:len(b.loops)-1]
		return err
	}
	b.loops = b.loops[:len(b.loops)-1]
	b.e.Mark(contLbl)
	b.e.IncMem(RSP, eoff)
	b.e.Jmp(loopLbl)
	b.e.Mark(endLbl)
	return nil
}

// emitForIn lowers `for x in arr { body }` over int arrays (Phase 150A).
//
// Layout contract (see scanLets): the array header owns two frame slots
// (base at off, length at off+8); the N int elements sit immediately
// after at [off+16 + i*8]. The loop keeps a hidden 8-byte index slot
// reserved after the element area; bound checks read the header length
// in place (CmpMemReg) and elements load via the scaled form with the
// array base as SIB base ΓÇö never rsp ΓÇö so rsp never moves inside the
// loop and every frame slot address stays stable (Phase 147's rule).
// `break`/`continue` reuse the loop-label stack, so control flow nests
// with while/C-for bodies identically. Map iteration (KeyName != "")
// and non-array iterables stay loud K145 (150B work).
// checkPushArgs validates push(arr, v): an array receiver (a variable, since
// the header is a frame pair) and an int element. Phase 150B v1 keeps push
// to int arrays; a float or string element is a loud refusal rather than a
// silent truncation.
func (b *Builder) checkPushArgs(x *parser.CallExpr) error {
	if x.Module != "" || x.IsCFunc {
		return fmt.Errorf("error[K145]: module-qualified and C-interop calls are not supported (call to '%s')", x.Function)
	}
	if len(x.Args) != 2 {
		return fmt.Errorf("error[K145]: push() takes exactly 2 arguments (got %d)", len(x.Args))
	}
	if _, ok := x.Args[0].(*parser.Identifier); !ok {
		return fmt.Errorf("error[K145]: push() requires an array variable (got %T)", x.Args[0])
	}
	rk, err := b.exprKind(x.Args[0])
	if err != nil {
		return err
	}
	if rk != KindArray {
		return fmt.Errorf("error[K145]: push() requires an array receiver (got %s)", kindName(rk))
	}
	vk, err := b.exprKind(x.Args[1])
	if err != nil {
		return err
	}
	if vk != KindInt {
		return fmt.Errorf("error[K145]: push() element must be int (got %s)", kindName(vk))
	}
	return nil
}

// emitPush lowers `let name = push(arr, v)`.
//
// push is functional: it allocates a *new* (base, len+1) array in the arena,
// copies the old elements, and appends v. The old array is untouched (the
// arena is bump-only, so nothing is freed or moved) ΓÇö which means indexing,
// len and for-in all keep working on the result through the unchanged
// two-slot header, and the pre-existing source array is still readable.
//
// Elements are 8-byte ints, so the copy uses the scaled 64-bit load/store
// forms; rsp never moves (the whole frame stays at fixed offsets).
func (b *Builder) emitPush(name string, x *parser.CallExpr) error {
	if err := b.checkPushArgs(x); err != nil {
		return err
	}
	if b.heapSize <= 0 {
		return fmt.Errorf("error[K145]: internal: push() reached emission with no heap arena (the push pre-pass missed this site)")
	}
	// A push inside a loop can run an unbounded number of times, which the
	// compile-time arena size cannot cover. Refuse it by name rather than let
	// the program exhaust the arena and trap at an arbitrary iteration.
	if b.pushInLoop {
		return fmt.Errorf("error[K145]: push() inside a loop is not supported on the native target (the heap arena is sized at compile time, so a repeated push cannot be bounded)")
	}
	src := x.Args[0].(*parser.Identifier)
	off := b.slots[src.Name]
	// Everything the post-allocation work needs is staged in the frame first,
	// so the alloc call cannot be relied on to preserve anything: it uses
	// RAX/RCX/R10/R11 and takes RDI, and relying on R8/R9 surviving would be
	// exactly the kind of implicit contract that broke in Phase 147.
	stage := b.strTemp
	// value
	if err := b.emitExpr(x.Args[1], 0); err != nil {
		return err
	}
	b.e.StoreStack(RAX, stage)
	// old base / old len
	b.e.LoadStack(RAX, off)
	b.e.StoreStack(RAX, stage+8)
	b.e.LoadStack(RAX, off+8)
	b.e.StoreStack(RAX, stage+16)
	// bytes = (old len + 1) * 8
	//
	// The +1 is the appended element, not a byte count: the arena must hold
	// exactly oldlen+1 8-byte elements. A previous +8 here over-allocated
	// the copy destination, and the same mistake in the header below set
	// the pushed array's LENGTH to oldlen+8, so len() and every for-in over
	// a pushed array saw eight phantom trailing elements.
	b.e.LoadStack(RDI, stage+16)
	b.e.AddRegImm32(RDI, 1)
	b.e.ShlRegImm(RDI, 3)
	b.e.Call("alloc") // RAX = new base
	b.e.StoreStack(RAX, stage+24)
	// Copy the old elements: [oldbase + i*8] -> [newbase + i*8], i < old len.
	b.e.LoadStack(R8, stage+8)   // old base
	b.e.LoadStack(R9, stage+16)  // old len
	b.e.LoadStack(R10, stage+24) // new base
	loop := b.fresh("push$cp")
	done := b.fresh("push$done")
	b.e.XorRegReg(RDX)
	b.e.Mark(loop)
	b.e.CmpRegReg(RDX, R9)
	b.e.Jae(done)
	b.e.LoadScaled64(RAX, R8, RDX, 8, 0)
	b.e.StoreScaled64(RAX, R10, RDX, 8, 0)
	b.e.IncReg(RDX)
	b.e.Jmp(loop)
	b.e.Mark(done)
	// Append v at [newbase + oldlen*8] ΓÇö a scaled store with the old length
	// as the index, so no separate address computation is needed.
	b.e.LoadStack(RAX, stage)
	b.e.StoreScaled64(RAX, R10, R9, 8, 0)
	// Header: base = newbase, len = old len + 1. The +1 counts the appended
	// ELEMENT (see the allocation above): the header length is what len()
	// and for-in read, so an 8 here would make a 3-element array report 10.
	dst := b.slots[name]
	b.e.LoadStack(RAX, stage+24)
	b.e.StoreStack(RAX, dst)
	b.e.LoadStack(RAX, stage+16)
	b.e.AddRegImm32(RAX, 1)
	b.e.StoreStack(RAX, dst+8)
	return nil
}

func (b *Builder) emitForIn(n *parser.ForInStmt, fname string) error {
	// The key/value form (`for k, v in m`) is checked FIRST so it keeps its
	// own precise diagnostic even when the iterable is not a variable. Only
	// the single-binding form is lowered, over an array or a map.
	if n.KeyName != "" {
		return fmt.Errorf("error[K145]: for-in over maps is not supported on the native target yet (int arrays only)")
	}
	base, ok := n.Iter.(*parser.Identifier)
	if !ok {
		return fmt.Errorf("error[K145]: for-in iterates a variable on the native target (got %T)", n.Iter)
	}
	// Phase 150B3c: a map iterates its KEYS, in insertion order, which is
	// exactly the linear-scan order the C runtime's map iteration uses.
	if b.kinds[base.Name] == KindMap {
		return b.emitForInMap(n, base, fname)
	}
	off, ok := b.slots[base.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", base.Name)
	}
	if b.kinds[base.Name] != KindArray {
		return fmt.Errorf("error[K145]: for-in iterates an array on the native target (got %s '%s')", kindName(b.kinds[base.Name]), base.Name)
	}
	eoff, ok := b.forIdx[n]
	if !ok {
		return fmt.Errorf("error[K145]: for-in index slot missing (layout bug)")
	}
	voff, ok := b.slots[n.VarName]
	if !ok {
		return fmt.Errorf("error[K145]: for-in variable '%s' has no slot (layout bug)", n.VarName)
	}
	b.e.XorRegReg(RAX)
	b.e.StoreStack(RAX, eoff)
	loopLbl := b.fresh("forin")
	endLbl := b.fresh("forinend")
	contLbl := b.fresh("forincont")
	b.e.Mark(loopLbl)
	b.e.LoadStack(RCX, eoff)
	// CmpMemReg computes [len] - i, so the loop continues while that is
	// strictly positive: the exit branch is jle (i >= len), NOT jge.
	b.e.CmpMemReg(RSP, off+8, RCX)
	b.e.Jle(endLbl)
	b.loops = append(b.loops, loopTgt{brk: endLbl, cont: contLbl})
	b.e.LoadStack(RBX, off)
	b.e.LoadScaled64(RAX, RBX, RCX, 8, 0)
	b.e.StoreStack(RAX, voff)
	if err := b.emitStmts(n.Body, fname); err != nil {
		b.loops = b.loops[:len(b.loops)-1]
		return err
	}
	b.loops = b.loops[:len(b.loops)-1]
	b.e.Mark(contLbl)
	b.e.IncMem(RSP, eoff)
	b.e.Jmp(loopLbl)
	b.e.Mark(endLbl)
	return nil
}

func (b *Builder) emitPrint(n *parser.PrintStmt) error {
	isStr, err := b.isStringExpr(n.Value)
	if err != nil {
		return err
	}
	if isStr {
		if err := b.emitStr(n.Value, 0); err != nil {
			return err
		}
		b.e.Call("print_str")
		return nil
	}
	// Phase 150A: a float prints through print_float (a %g-compatible
	// formatter). print_int would render the IEEE-754 bit pattern as a
	// decimal integer, so the dispatch must be by kind, not by arity.
	if k, err := b.exprKind(n.Value); err != nil {
		return err
	} else if k == KindFloat {
		if err := b.emitFloat(n.Value, 0); err != nil {
			return err
		}
		b.e.MovRegReg(RDI, RAX)
		b.e.Call("print_float")
		return nil
	} else if k == KindStruct {
		// Phase 150B3b: a record has no printable form. Printing one would
		// render its ADDRESS as a decimal, which is technically what the
		// int path would do and is never what the program meant, so it is
		// refused by name instead.
		return fmt.Errorf("error[K145]: cannot print a struct value (print one of its fields)")
	}
	if err := b.emitExpr(n.Value, 0); err != nil {
		return err
	}
	b.e.MovRegReg(RDI, RAX)
	b.e.Call("print_int")
	return nil
}

func (b *Builder) emitReturn(n *parser.ReturnStmt, isMain bool) error {
	if n.Value == nil {
		b.e.XorRegReg(RAX)
		return nil
	}
	if isStr, err := b.isStringExpr(n.Value); err != nil {
		return err
	} else if isStr {
		// Phase 148: string-return convention is (RAX=ptr, RDX=len).
		// main keeps the int-only rule (exit codes are ints).
		if isMain {
			return fmt.Errorf("error[K145]: string return values are not supported (function must return int)")
		}
		if err := b.emitStr(n.Value, 0); err != nil {
			return err
		}
		b.e.MovRegReg(RAX, RDI)
		b.e.MovRegReg(RDX, RSI)
		return nil
	}
	// Phase 150A Step 1: a non-main float return already leaves the bits in
	// RAX (emitExpr -> emitFloat), which is the one-unit float return
	// convention; main keeps the int-only rule because its value becomes the
	// process exit code.
	if isMain {
		if k, err := b.exprKind(n.Value); err != nil {
			return err
		} else if k == KindFloat {
			return fmt.Errorf("error[K145]: floating-point return values are not supported (function must return int)")
		} else if k == KindStruct {
			// Phase 150B3b: main's value becomes the process exit code, and
			// a record address truncated to an exit code would be meaningless.
			return fmt.Errorf("error[K145]: struct return values are not supported (main must return int)")
		}
	}
	// Phase 150B3b: a record return is the address in RAX -- the same one-unit
	// convention an int uses, so emitExpr's record load is already correct.
	// A returned LITERAL is the one case that must build a record here: the
	// area it writes into was reserved by the layout pass against this exact
	// return node, and the address of that area is the return value.
	if lit, ok := n.Value.(*parser.StructLiteral); ok {
		off, reserved := b.retRec[n]
		if !reserved {
			return fmt.Errorf("error[K145]: internal: returned record literal has no reserved field area")
		}
		if err := b.emitStructArea(off, lit); err != nil {
			return err
		}
		b.e.LeaRegStack(RAX, off+8)
		return nil
	}
	return b.emitExpr(n.Value, 0)
}

func (b *Builder) isStringExpr(n parser.Node) (bool, error) {
	k, err := b.exprKind(n)
	if err != nil {
		return false, err
	}
	return k == KindString, nil
}

// exprKind classifies a value expression (Phase 150A). Ints and floats
// are distinguished so float arithmetic never silently truncates; arrays
// are fat (ptr+len) values. Binary/unary operators inherit int (float
// operators are checked at emission); calls follow the callee's inferred
// return kind. Anything else is a loud K145.
func (b *Builder) exprKind(n parser.Node) (int, error) {
	switch x := n.(type) {
	case *parser.StringLiteral:
		return KindString, nil
	case *parser.IntLiteral:
		return KindInt, nil
	case *parser.BoolLiteral:
		return KindInt, nil
	case *parser.Float64Literal:
		return KindFloat, nil
	case *parser.AtomicOp:
		// v1.2.13: atomics are refused on the native target (no lock
		// prefix / fence emission). Classified as int so the classifier
		// does not report a type error before the capability refusal fires.
		return KindInt, nil
	case *parser.Identifier:
		k, ok := b.kinds[x.Name]
		if !ok {
			return KindInt, fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
		}
		return k, nil
	case *parser.BinaryExpr:
		// Phase 150A: arithmetic inherits float when either operand is
		// float (mixed int+float is rejected loudly at emission);
		// comparisons always yield int.
		switch x.Operator {
		case "+", "-", "*", "/", "%":
			lk, err := b.exprKind(x.Left)
			if err != nil {
				return KindInt, err
			}
			rk, err := b.exprKind(x.Right)
			if err != nil {
				return KindInt, err
			}
			// Phase 150B: an operator over two strings is a string operation
			// whichever it is, so emitStr owns the decision: `+` concatenates
			// and every other operator gets the precise
			// "unsupported string operator" message. Classifying only `+` here
			// would route `s - "c"` into the int path, which reports the far
			// less helpful "string 's' in int position".
			if lk == KindString && rk == KindString {
				return KindString, nil
			}
			if lk == KindFloat || rk == KindFloat {
				return KindFloat, nil
			}
			return KindInt, nil
		default:
			return KindInt, nil
		}
	case *parser.UnaryExpr:
		return b.exprKind(x.Operand)
	case *parser.CallExpr:
		// Phase 152-B1: the string codecs are string -> string, so their kind
		// must be KindString or the result flows into the int path.
		if x.Module == "" && !x.IsCFunc {
			switch x.Function {
			case "trim", "hex_decode_bytes", "hex_encode_bytes", "base64_encode_bytes", "base64_decode_bytes", "sha256_hex":
				if err := b.checkStringCodecArgs(x); err != nil {
					return KindInt, err
				}
				return KindString, nil
			}
		}
		if x.Module == "" && !x.IsCFunc {
			switch x.Function {
			case "int", "contains", "hasKey", "utf8_valid_bytes":
				return KindInt, nil
			case "str", "substr", "sha512_hex":
				return KindString, nil
			case "split", "str_split":
				return KindStringArray, nil
			case "map_keys_of":
				return KindArray, nil
			}
		}
		// len(arr) classifies int; push(arr, v) classifies array. Both
		// are validated here rather than accepted blindly, so an
		// unsupported receiver is rejected by the classifier that every
		// other path already consults.
		if x.Function == "len" {
			if err := b.checkLenArgs(x); err != nil {
				return KindInt, err
			}
			return KindInt, nil
		}
		if x.Function == "push" {
			// Phase 150B: push allocates a new (base, len+1) array in the
			// arena, so it is a real array constructor now. Validated here
			// rather than blindly, so the receiver/value kinds are checked by
			// the classifier every other path already consults.
			if err := b.checkPushArgs(x); err != nil {
				return KindInt, err
			}
			return KindArray, nil
		}
		// Phase 148: kind follows the callee's inferred return kind
		// (unknown callees already fail loudly at emission).
		if k, ok := b.retKind[x.Function]; ok {
			return k, nil
		}
		return KindInt, nil
	case *parser.SliceExpr:
		// Phase 150B: s[a:b] over a string yields a string (a view into the
		// same bytes ΓÇö no copy, and no allocation). Slicing an array or an
		// int stays a loud refusal: the element-size and bounds rules differ
		// and deserve their own executed goldens rather than a shared path.
		tk, err := b.exprKind(x.Target)
		if err != nil {
			return KindInt, err
		}
		if tk != KindString {
			return KindInt, fmt.Errorf("error[K145]: slice target must be a string (got %s)", kindName(tk))
		}
		return KindString, nil
	case *parser.ArrayLiteral:
		// Phase 150A: int-element literals only (element kinds are
		// checked at emission, where the diagnostic names the index).
		return KindArray, nil
	case *parser.MapLiteral:
		// Phase 150B3c: a map is one unit (the header address in the
		// arena). Key and value kinds are checked at emission, where the
		// diagnostic can name the offending entry.
		return KindMap, nil
	case *parser.StructLiteral:
		// Phase 150B3b: a record literal is one unit (the area address).
		// The field kinds are checked at emission, where the diagnostic can
		// name the offending field.
		if _, ok := b.structs[x.TypeName]; !ok {
			return KindInt, fmt.Errorf("error[K145]: unknown struct type '%s'", x.TypeName)
		}
		return KindStruct, nil
	case *parser.DotExpr:
		// Phase 150B3b: a field read has the FIELD's kind. The record's
		// type comes from the receiver name, so a chained or computed
		// receiver is a loud refusal rather than a guess.
		return b.fieldKind(x)
	case *parser.IndexExpr:
		// A map read yields the kind of its VALUES, so a program can print
		// m[k] directly. An array read yields int (the length lives in the
		// header). Any other receiver is a loud refusal.
		if id, ok := x.Left.(*parser.Identifier); ok {
			if b.kinds[id.Name] == KindMap {
				return b.mapValueKind(id.Name)
			}
		}
		kIdx, errIdx := b.exprKind(x.Left)
		if errIdx != nil {
			return KindInt, errIdx
		}
		if kIdx == KindArray {
			return KindInt, nil
		}
		if kIdx == KindString {
			return KindString, nil
		}
		if kIdx == KindStringArray {
			return KindString, nil
		}
		return KindInt, fmt.Errorf("error[K145]: index target must be an array or a map (got %s)", kindName(kIdx))
	default:
		return KindInt, fmt.Errorf("error[K145]: unsupported expression %T", n)
	}
}

// fieldOf resolves a `rec.field` access to the record's declared type, the
// field's byte offset within the area, and the field's value kind.
//
// The receiver must be a plain identifier bound to a record: a record
// parameter (annotated) or a local bound to a literal. A chained access
// (`a.b.c`) or a computed receiver is a loud K145, because resolving it would
// need an expression-level type that 150B3b deliberately does not track -- and
// guessing a layout is exactly the miscompile this design refuses to allow.
func (b *Builder) fieldOf(x *parser.DotExpr) (typeName string, off, kind int, err error) {
	id, ok := x.Left.(*parser.Identifier)
	if !ok {
		return "", 0, 0, fmt.Errorf("error[K145]: record field access needs a record variable (got %T)", x.Left)
	}
	t := b.structNames[id.Name]
	if t == "" {
		return "", 0, 0, fmt.Errorf("error[K145]: '%s' is not a record (annotate the parameter with a struct type, or bind a struct literal)", id.Name)
	}
	si := b.structs[t]
	off, kind, ok = si.structField(x.Right)
	if !ok {
		return "", 0, 0, fmt.Errorf("error[K145]: unknown field '%s' in struct '%s'", x.Right, t)
	}
	return t, off, kind, nil
}

// fieldKind is the exprKind entry point for `rec.field`.
func (b *Builder) fieldKind(x *parser.DotExpr) (int, error) {
	_, _, kind, err := b.fieldOf(x)
	return kind, err
}

func (b *Builder) emitExpr(n parser.Node, depth int) error {
	switch x := n.(type) {
	case *parser.IntLiteral:
		b.e.MovRegImm64(RAX, uint64(parseIntLit(x.Value)))
		return nil
	case *parser.BoolLiteral:
		if x.Value {
			b.e.MovRegImm64(RAX, 1)
		} else {
			b.e.XorRegReg(RAX)
		}
		return nil
	case *parser.Identifier:
		// Phase 150A Step 1: a float identifier carries its IEEE-754 bits
		// in its single slot; a string identifier is two units.
		if b.kinds[x.Name] == KindFloat {
			return b.emitFloat(x, depth)
		}
		// Phase 150B3b: a record identifier evaluates to its ADDRESS, which
		// is exactly what the slot already holds. Reusing the int load keeps
		// one lowering for both "the record" and "the number" without a
		// separate path that could drift.
		if b.kinds[x.Name] == KindStruct || b.kinds[x.Name] == KindMap {
			off, ok := b.slots[x.Name]
			if !ok {
				return fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
			}
			b.e.LoadStack(RAX, off)
			return nil
		}
		if b.kinds[x.Name] != KindInt {
			return fmt.Errorf("error[K145]: %s '%s' in int position", kindName(b.kinds[x.Name]), x.Name)
		}
		// Phase 150C: an int local the allocator claimed is read straight
		// out of its register; everything else is the pre-150C frame load.
		if reg, ok := b.regOfFor(x.Name); ok {
			b.e.MovRegReg(RAX, reg)
			return nil
		}
		off, ok := b.slots[x.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
		}
		b.e.LoadStack(RAX, off)
		return nil
	case *parser.Float64Literal:
		return b.emitFloat(x, depth)
	case *parser.AtomicOp:
		// v1.2.13: atomics are a capability boundary on the native target.
		// The native runtime has no lock prefix / fence emission, so an
		// atomic operation is refused BY NAME rather than emitting a call
		// to a label that does not exist. The C23 path keeps the full
		// @atomic_* surface via C11 stdatomic.
		return fmt.Errorf("error[K145]: '@atomic_%s' is not available on the native target (the native runtime has no atomic primitives). The C23 path keeps the full atomic surface -- build with --target c23", x.Op)
	case *parser.BinaryExpr:
		return b.emitBinary(x, depth)
	case *parser.UnaryExpr:
		if x.Operator != "-" {
			return fmt.Errorf("error[K145]: unsupported unary operator '%s'", x.Operator)
		}
		k, err := b.exprKind(x.Operand)
		if err != nil {
			return err
		}
		if k == KindFloat {
			// Phase 150A: negation flips the sign bit instead of computing
			// 0.0 - x (see emitFloatNeg).
			if err := b.emitFloat(x.Operand, depth); err != nil {
				return err
			}
			b.emitFloatNeg()
			return nil
		}
		if err := b.emitExpr(x.Operand, depth); err != nil {
			return err
		}
		b.e.NegReg(RAX)
		return nil
	case *parser.CallExpr:
		if x.Function == "len" && x.Module == "" && !x.IsCFunc {
			return b.emitLen(x)
		}
		// Phase 152-B1: the string builtins, before the user-call path.
		if x.Module == "" && !x.IsCFunc {
			switch x.Function {
			case "trim", "hex_decode_bytes", "base64_encode_bytes", "base64_decode_bytes", "sha256_hex":
				return b.emitStringCodec(x, depth)
			}
		}
		return b.emitCallValue(x, depth)
	case *parser.ArrayLiteral:
		return b.emitArrayLit(x)
	case *parser.IndexExpr:
		// A map read dispatches to the map path; an array read keeps the
		// checked-index lowering.
		if id, ok := x.Left.(*parser.Identifier); ok && b.kinds[id.Name] == KindMap {
			return b.emitMapIndex(x, depth)
		}
		return b.emitArrayIndex(x, depth)
	case *parser.DotExpr:
		// Phase 150B3b: a field read is one load at a constant displacement
		// from the record address. A string field is TWO loads (ptr at the
		// offset, len at offset+8) and lands in the (RDI, RSI) string
		// convention; every other field is a single unit in RAX.
		return b.emitFieldRead(x)
	case *parser.StructLiteral:
		// A record literal lowers at its `let` binding, where the field area
		// is reserved in this frame (see scanLets). Anywhere else there is
		// no area to build into, so it is a loud refusal rather than a
		// silent allocation the layout pass never sized.
		return fmt.Errorf("error[K145]: struct literal outside let (records are built at their binding)")
	default:
		return fmt.Errorf("error[K145]: unsupported expression %T", n)
	}
}

// emitArrayLit lowers an int array literal (Phase 150A).
//
// The array value is (base, len): base points at the element area
// reserved in the frame right after the header (see scanLets), len is
// the element count. Elements evaluate through the int path one at a
// time (RAX) and store through the scaled form with the base as SIB
// base; rsp never moves. Non-int elements are a loud K145 naming the
// index ΓÇö never a silent truncation. The literal pattern is the only
// array constructor in 150A; push() returns a new array (see emitPush)
// because 150A arrays are fixed-footprint frame values.
func (b *Builder) emitArrayLit(x *parser.ArrayLiteral) error {
	return fmt.Errorf("error[K145]: array literal outside let (150A lowers literals at binding)")
}

// checkLenArgs validates the single-array receiver of the len builtin.
// Phase 150A: len() reads an array header length and nothing else ΓÇö a
// string receiver (whose length is the second unit) and a wrong arity are
// loud K145 rather than a silent read of the wrong slot.
func (b *Builder) checkLenArgs(x *parser.CallExpr) error {
	if x.Module != "" || x.IsCFunc {
		return fmt.Errorf("error[K145]: module-qualified and C-interop calls are not supported (call to '%s')", x.Function)
	}
	if len(x.Args) != 1 {
		return fmt.Errorf("error[K145]: len() takes exactly 1 argument (got %d)", len(x.Args))
	}
	k, err := b.exprKind(x.Args[0])
	if err != nil {
		return err
	}
	// Phase 150B3c: len() works on a map too, returning its entry count --
	// the header's first unit, the same load the array path uses for its
	// length slot.
	if k != KindArray && k != KindMap && k != KindString && k != KindStringArray {
		return fmt.Errorf("error[K145]: len() requires an array, map or string argument (got %s)", kindName(k))
	}
	return nil
}

// emitLen lowers len(arr) to the header length, one load with rsp fixed.
func (b *Builder) emitLen(x *parser.CallExpr) error {
	if err := b.checkLenArgs(x); err != nil {
		return err
	}
	// Reuse the index lowering's addressing: an identifier receiver is the
	// only shape both containers have, and the count is the first unit of
	// the header in each.
	base, ok := x.Args[0].(*parser.Identifier)
	if !ok {
		return fmt.Errorf("error[K145]: len() requires an array or map variable (got %T)", x.Args[0])
	}
	off, ok := b.slots[base.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", base.Name)
	}
	if b.kinds[base.Name] == KindMap {
		// The map address lives in the slot, so the count needs one
		// indirection more than an array's inline length.
		b.e.LoadStack(RBX, off)
		b.e.LoadBaseOff(RAX, RBX, mapCountOff)
		return nil
	}
	b.e.LoadStack(RAX, off+8)
	return nil
}

// emitArrayValue materializes the literal bound to name: the (base, len)
// header plus N int elements in the frame area reserved by scanLets. The
// binding site is the only place that owns the element stores.
//
// Frame contract (see scanLets): [off] = element-area base, [off+8] = element
// count, elements at [off+16 + i*8]. The base is stored in the frame and
// reloaded per element, so nothing depends on RBX surviving a nested
// expression evaluation, and rsp never moves.
func (b *Builder) emitArrayValue(name string, x *parser.ArrayLiteral) error {
	off := b.slots[name]
	b.e.LeaRegStack(RBX, off+16)
	b.e.StoreStack(RBX, off)
	b.e.MovRegImm64(RAX, uint64(len(x.Elements)))
	b.e.StoreStack(RAX, off+8)
	for i, el := range x.Elements {
		// Element kinds are validated up front so the diagnostic names the
		// offending index instead of failing deep inside the int path.
		k, err := b.exprKind(el)
		if err != nil {
			return err
		}
		if k != KindInt {
			return fmt.Errorf("error[K145]: array element %d must be int (got %s)", i, kindName(k))
		}
		if err := b.emitExpr(el, 0); err != nil {
			return err
		}
		// RAX holds the value; RCX becomes the element index; the base is
		// reloaded from the frame so the scaled store needs no assumption
		// about which registers the expression evaluation above clobbered.
		b.e.LoadStack(RBX, off)
		b.e.MovRegImm64(RCX, uint64(i))
		b.e.StoreScaled64(RAX, RBX, RCX, 8, 0)
	}
	return nil
}

// emitStructValue materializes the record literal bound to name.
//
// Frame contract (see scanLets): [off] holds the ADDRESS of the field area,
// and the area itself occupies [off+8, off+8+si.size). The slot therefore
// stores a pointer computed once with an LEA, and every field store is a
// constant-displacement store through that pointer.
//
// The pointer is RELOADED from the frame before each field store, for the same
// reason emitArrayValue reloads the element-area base: evaluating a field
// initialiser (an arbitrary expression, possibly a call) may clobber RBX, and
// a stale base would write the field into the wrong record. Nothing is
// allocated, so this path never touches the heap arena.
func (b *Builder) emitStructValue(name string, x *parser.StructLiteral) error {
	return b.emitStructArea(b.slots[name], x)
}

// emitStructArea is emitStructValue at an explicit slot offset.
//
// It is factored out because a record literal can be materialised in two
// places: a `let` binding and a `return`. Both need the same
// address-plus-field-area contract, and the return site has no name to look
// the slot up by, so the offset is passed in directly (scanLets records it in
// retRec, keyed by the ReturnStmt node).
func (b *Builder) emitStructArea(off int, x *parser.StructLiteral) error {
	si, ok := b.structs[x.TypeName]
	if !ok {
		return fmt.Errorf("error[K145]: unknown struct type '%s'", x.TypeName)
	}
	b.e.LeaRegStack(RBX, off+8)
	b.e.StoreStack(RBX, off)
	// Every declared field must be initialised exactly once. A missing or a
	// duplicate field is a loud K145: leaving a field uninitialised would
	// read whatever the frame happened to contain, which is precisely the
	// silent-garbage failure a fixed layout invites.
	seen := map[string]bool{}
	for _, f := range x.Fields {
		be, ok := f.(*parser.BinaryExpr)
		if !ok || be.Operator != "=" {
			return fmt.Errorf("error[K145]: struct field initialiser must be 'name: value' (got %T)", f)
		}
		id, ok := be.Left.(*parser.Identifier)
		if !ok {
			return fmt.Errorf("error[K145]: struct field name must be an identifier (got %T)", be.Left)
		}
		foff, fkind, ok := si.structField(id.Name)
		if !ok {
			return fmt.Errorf("error[K145]: unknown field '%s' in struct '%s'", id.Name, x.TypeName)
		}
		if seen[id.Name] {
			return fmt.Errorf("error[K145]: field '%s' initialised twice in struct '%s'", id.Name, x.TypeName)
		}
		seen[id.Name] = true
		got, err := b.exprKind(be.Right)
		if err != nil {
			return err
		}
		if got != fkind {
			return fmt.Errorf("error[K145]: field '%s' expects %s (got %s)", id.Name, kindName(fkind), kindName(got))
		}
		if fkind == KindString {
			if err := b.emitStr(be.Right, 0); err != nil {
				return err
			}
			// Reload the area base, then store ptr and len at the two
			// consecutive units of the string field.
			b.e.LoadStack(RBX, off)
			b.e.StoreBaseOff(RDI, RBX, foff)
			b.e.StoreBaseOff(RSI, RBX, foff+8)
			continue
		}
		if fkind == KindFloat {
			if err := b.emitFloat(be.Right, 0); err != nil {
				return err
			}
		} else if err := b.emitExpr(be.Right, 0); err != nil {
			return err
		}
		b.e.LoadStack(RBX, off)
		b.e.StoreBaseOff(RAX, RBX, foff)
	}
	if len(seen) != len(si.fields) {
		for _, f := range si.fields {
			if !seen[f.Name] {
				return fmt.Errorf("error[K145]: field '%s' of struct '%s' is not initialised", f.Name, x.TypeName)
			}
		}
	}
	return nil
}

// emitFieldRead lowers `rec.field` (Phase 150B3b).
//
// The record address is loaded from the receiver's slot, then a single load
// (two for a string field) at the field's constant displacement produces the
// value. rsp never moves and only RAX/RCX/RBX die, so this composes with every
// surrounding expression without disturbing staged operands.
func (b *Builder) emitFieldRead(x *parser.DotExpr) error {
	_, off, kind, err := b.fieldOf(x)
	if err != nil {
		return err
	}
	id := x.Left.(*parser.Identifier)
	slot, ok := b.slots[id.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
	}
	b.e.LoadStack(RBX, slot)
	if kind == KindString {
		b.e.LoadBaseOff(RDI, RBX, off)
		b.e.LoadBaseOff(RSI, RBX, off+8)
		return nil
	}
	b.e.LoadBaseOff(RAX, RBX, off)
	return nil
}

// emitFieldWrite lowers `rec.field = value` (Phase 150B3b): one store at the
// field's constant displacement from the record address.
//
// A string field writes both units (ptr then len). The value is evaluated
// BEFORE the record base is loaded, because that evaluation may clobber RBX --
// the same discipline the array element store follows.
func (b *Builder) emitFieldWrite(x *parser.DotExpr, val parser.Node) error {
	_, off, kind, err := b.fieldOf(x)
	if err != nil {
		return err
	}
	// Check the assigned kind BEFORE evaluating, so `p.x = "s"` on an int
	// field names the field and both types instead of failing later inside
	// the int path with a message about the expression shape.
	got, err := b.exprKind(val)
	if err != nil {
		return err
	}
	if got != kind {
		return fmt.Errorf("error[K145]: field '%s' expects %s (got %s)", x.Right, kindName(kind), kindName(got))
	}
	if kind == KindString {
		if err := b.emitStr(val, 0); err != nil {
			return err
		}
		// Stage the pair in the frame: the record base must be loaded into
		// RBX between the two stores, and RDI/RSI have to survive it.
		// scanValueUsage counts a string-field assignment as a string
		// operation, so the staging area is reserved whenever this path is
		// reachable; the guard turns any future gap into a diagnostic
		// instead of a store into the wrong frame offset.
		base := b.strTemp
		if base == 0 && !b.usesConcat && !b.usesStrEq && !b.usesStrSlice && !b.usesPush && !b.usesStrField {
			return fmt.Errorf("error[K145]: internal: string field assignment reached without the string staging area")
		}
		b.e.StoreStack(RDI, base)
		b.e.StoreStack(RSI, base+8)
		id := x.Left.(*parser.Identifier)
		slot, ok := b.slots[id.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
		}
		b.e.LoadStack(RBX, slot)
		b.e.LoadStack(RDI, base)
		b.e.LoadStack(RSI, base+8)
		b.e.StoreBaseOff(RDI, RBX, off)
		b.e.StoreBaseOff(RSI, RBX, off+8)
		return nil
	}
	if kind == KindFloat {
		if err := b.emitFloat(val, 0); err != nil {
			return err
		}
	} else if err := b.emitExpr(val, 0); err != nil {
		return err
	}
	id := x.Left.(*parser.Identifier)
	slot, ok := b.slots[id.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", id.Name)
	}
	// The value is in RAX; load the record base into RBX without touching RAX.
	b.e.LoadStack(RBX, slot)
	b.e.StoreBaseOff(RAX, RBX, off)
	return nil
}

// emitArrayIndex lowers arr[i] over int arrays (Phase 150A): bounds
// are checked against the header length, with a Phase-100 runtime
// error on violation (negative or past-the-end), matching the C
// backend's karkain_checked_get/set contract exactly: the same
// "array index out of range" kind, the same `file:line`, on the same
// stream, ending in exit(1).
//
// Phase 152-B0: this used to be an Int3 trap, which the 150A comment
// recorded as temporary ("the native target has no stderr runtime
// diagnostic yet ΓÇö 150B wires the message"). The reporter now exists, so
// the trap is replaced by the real diagnostic.
//
// string SLICE bounds are deliberately left as an Int3: C23's
// karkain_slice clamps bounds instead of raising, so there is no reference
// diagnostic to match and the semantics need an explicit language decision.
// emitArrayIndex lowers arr[i] or s[i]. Array indexing returns an int element;
// string indexing returns a one-byte string view (ptr=s.ptr+i, len=1).
func (b *Builder) emitArrayIndex(x *parser.IndexExpr, depth int) error {
	base, ok := x.Left.(*parser.Identifier)
	if !ok {
		return fmt.Errorf("error[K145]: index target must be a variable (got %T)", x.Left)
	}
	off, ok := b.slots[base.Name]
	if !ok {
		return fmt.Errorf("error[K145]: undefined identifier '%s'", base.Name)
	}
	if b.kinds[base.Name] == KindArray {
		// Array index: int element at [base + i*8]
		if err := b.emitExpr(x.Index, depth+1); err != nil {
			return err
		}
		b.e.MovRegReg(RCX, RAX)
		b.e.LoadStack(RBX, off)
		b.e.LoadStack(RAX, off+8)
		// Bounds: 0 <= i < len
		if err := b.requireRuntimeErrorSite("array index out of range", x.Line); err != nil {
			return err
		}
		b.e.TestRegReg(RCX, RCX)
		badLbl := b.fresh("idxbad")
		doneLbl := b.fresh("idxok")
		b.e.Jns(badLbl + "$neg")
		b.e.Jmp(badLbl + "$fail")
		b.e.Mark(badLbl + "$neg")
		b.e.CmpRegReg(RCX, RAX)
		b.e.Jge(badLbl + "$fail")
		b.e.LoadScaled64(RAX, RBX, RCX, 8, 0)
		b.e.Jmp(doneLbl)
		b.e.Mark(badLbl + "$fail")
		// Arguments: kind (ptr,len), file (ptr,len), line
		b.rodataRef(RDI, "array index out of range")
		b.e.MovRegImm32(RSI, uint32(len("array index out of range")))
		b.rodataRef(RDX, b.sourceBase())
		b.e.MovRegImm32(RCX, uint32(len(b.sourceBase())))
		b.e.MovRegImm32(R8, uint32(x.Line))
		b.e.Call("karkain_runtime_error")
		b.e.Mark(doneLbl)
		return nil
	}
	if b.kinds[base.Name] == KindString {
		// String index: one-byte string view at s.ptr + i
		if err := b.emitExpr(x.Index, depth+1); err != nil {
			return err
		}
		b.e.MovRegReg(RCX, RAX)       // RCX = index i
		b.e.LoadStack(RBX, off)       // RBX = s.ptr
		b.e.LoadStack(RAX, off+8)     // RAX = s.len
		// Bounds: 0 <= i < len
		if err := b.requireRuntimeErrorSite("string index out of range", x.Line); err != nil {
			return err
		}
		b.e.TestRegReg(RCX, RCX)
		badLbl := b.fresh("sidxbad")
		doneLbl := b.fresh("sidxok")
		b.e.Jns(badLbl + "$neg")
		b.e.Jmp(badLbl + "$fail")
		b.e.Mark(badLbl + "$neg")
		b.e.CmpRegReg(RCX, RAX)
		b.e.Jge(badLbl + "$fail")
		// Result: (ptr = s.ptr + i, len = 1) in (RDI, RSI)
		b.e.AddRegReg(RBX, RCX)       // RBX = s.ptr + i
		b.e.MovRegReg(RDI, RBX)       // RDI = ptr
		b.e.MovRegImm32(RSI, 1)       // RSI = len = 1
		b.e.Jmp(doneLbl)
		b.e.Mark(badLbl + "$fail")
		// Arguments: kind (ptr,len), file (ptr,len), line
		b.rodataRef(RDI, "string index out of range")
		b.e.MovRegImm32(RSI, uint32(len("string index out of range")))
		b.rodataRef(RDX, b.sourceBase())
		b.e.MovRegImm32(RCX, uint32(len(b.sourceBase())))
		b.e.MovRegImm32(R8, uint32(x.Line))
		b.e.Call("karkain_runtime_error")
		b.e.Mark(doneLbl)
		return nil
	}
	return fmt.Errorf("error[K145]: index target must be an array or string (got %s '%s')", kindName(b.kinds[base.Name]), base.Name)
}

func (b *Builder) sourceBase() string {
	return b.sourceFile
}

// requireRuntimeErrorSite guards the one precondition the reporter needs: it
// must actually be emitted. Reaching a call to a label that was never emitted
// would panic at link time, so a site that can raise without the reporter
// present is a loud internal error instead.
func (b *Builder) requireRuntimeErrorSite(kind string, line int) error {
	if !b.usesRuntimeError {
		return fmt.Errorf("error[K145]: internal: a runtime-error site (%s) reached emission but usesRuntimeError is false (the pre-pass missed this program)", kind)
	}
	return nil
}

// emitFloat lowers a float64 expression, leaving the IEEE-754 bit pattern in
// RAX ΓÇö the approved Phase-150A representation (float64 -> bits -> RAX), one
// 8-byte unit exactly like an int.
//
// Phase 150A: literals, float variables, the four arithmetic operators,
// unary minus and float-returning calls. The recursion re-enters the same
// depth-indexed scratch discipline the int path uses, so a nested float
// expression (1.5 + 2.5 * 0.5, -(1.0 / 4.0), f(x)) lowers with rsp fixed.
// Anything that cannot produce a float64 bit pattern is a loud K145 rather
// than a silent reinterpretation of the pattern as an integer.
func (b *Builder) emitFloat(n parser.Node, depth int) error {
	switch x := n.(type) {
	case *parser.Float64Literal:
		v, err := strconv.ParseFloat(x.Value, 64)
		if err != nil {
			return fmt.Errorf("error[K145]: invalid float literal '%s'", x.Value)
		}
		// The parsed pattern is materialized verbatim ΓÇö no rounding and no
		// sign-bit normalization ΓÇö so the bits of 0.0 and -0.0 stay
		// distinct (the parser lexes a leading '-' as TokenMinus, so a
		// negative literal arrives here without its sign; see the
		// unary-minus guard in emitExpr).
		b.e.MovRegImm64(RAX, math.Float64bits(v))
		return nil
	case *parser.Identifier:
		if b.kinds[x.Name] != KindFloat {
			return fmt.Errorf("error[K145]: %s '%s' in float position", kindName(b.kinds[x.Name]), x.Name)
		}
		off, ok := b.slots[x.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
		}
		// One unit, like the int path: the stored 64-bit pattern is
		// reloaded unchanged and rsp never moves.
		b.e.LoadStack(RAX, off)
		return nil
	case *parser.BinaryExpr:
		// Arithmetic inherits float; a mixed int+float pair was already
		// rejected by the caller that classified the expression, and the
		// kind check repeats here so a direct emitFloat entry is safe too.
		lk, err := b.exprKind(x.Left)
		if err != nil {
			return err
		}
		rk, err := b.exprKind(x.Right)
		if err != nil {
			return err
		}
		if lk != KindFloat || rk != KindFloat {
			return fmt.Errorf("error[K145]: mixed %s and %s in arithmetic (no implicit numeric conversion)", kindName(lk), kindName(rk))
		}
		return b.emitFloatBinary(x, depth)
	case *parser.UnaryExpr:
		if x.Operator != "-" {
			return fmt.Errorf("error[K145]: unsupported unary operator '%s'", x.Operator)
		}
		if err := b.emitFloat(x.Operand, depth); err != nil {
			return err
		}
		b.emitFloatNeg()
		return nil
	case *parser.CallExpr:
		// A float-returning call already leaves its f64 bits in RAX (the
		// one-unit return convention). retKindOf pinned the callee's
		// return kind, so an int callee reaching here is a kind error.
		if k, ok := b.retKind[x.Function]; !ok || k != KindFloat {
			return fmt.Errorf("error[K145]: %s call in float position (call to '%s')", kindName(b.exprKindOrInt(x)), x.Function)
		}
		return b.emitCallValue(x, depth)
	case *parser.DotExpr:
		// Phase 150B3b: a float FIELD is a float value. emitFieldRead loads
		// the IEEE-754 bits into RAX, which is exactly the float contract,
		// so the kind check is the only thing needed here.
		if _, _, kind, err := b.fieldOf(x); err != nil {
			return err
		} else if kind != KindFloat {
			return fmt.Errorf("error[K145]: field '%s' is %s, not a float", x.Right, kindName(kind))
		}
		return b.emitFieldRead(x)
	default:
		return fmt.Errorf("error[K145]: unsupported float expression %T", n)
	}
}

// emitFloatNeg flips the sign bit of the f64 pattern in RAX. XOR with 1<<63
// is exact for every finite value ΓÇö both zeros and NaN payloads keep their
// magnitude ΓÇö so -0.0 stays -0.0 where a 0.0 - x or an integer NegReg would
// silently destroy it. Shared by emitExpr's int/float dispatch and emitFloat's
// unary case so the two paths cannot drift.
func (b *Builder) emitFloatNeg() {
	b.e.MovRegImm64(RCX, 1<<63)
	b.e.MovXmmRegGp(XMM1, RCX)
	b.e.MovXmmRegGp(XMM0, RAX)
	b.e.XorpdXmmXmm(XMM0, XMM1)
	b.e.MovGpRegXmm(RAX, XMM0)
}

// exprKindOrInt is a diagnostic-only kind lookup: it never reports an error,
// so a K145 message can still name the operand kind it refused.
func (b *Builder) exprKindOrInt(n parser.Node) int {
	k, err := b.exprKind(n)
	if err != nil {
		return KindInt
	}
	return k
}

func (b *Builder) emitStr(n parser.Node, depth int) error {
	switch x := n.(type) {
	case *parser.StringLiteral:
		off := b.internRodata(x.Value)
		b.patches = append(b.patches, addrPatch{pos: b.e.imm64Patch(RDI), roOff: off})
		b.e.MovRegImm32(RSI, uint32(len(x.Value)))
		return nil
	case *parser.Identifier:
		if b.kinds[x.Name] != KindString {
			return fmt.Errorf("error[K145]: %s '%s' in string position", kindName(b.kinds[x.Name]), x.Name)
		}
		off, ok := b.slots[x.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", x.Name)
		}
		b.e.LoadStack(RDI, off)
		b.e.LoadStack(RSI, off+8)
		return nil
	case *parser.CallExpr:
		// Phase 152-B1: the string builtins already leave their result in the
		// (RDI, RSI) string convention, which is exactly what this function
		// wants -- unlike a user call, which returns (RAX=ptr, RDX=len).
		if x.Module == "" && !x.IsCFunc {
			switch x.Function {
			case "trim", "hex_decode_bytes", "base64_encode_bytes", "base64_decode_bytes", "sha256_hex":
				return b.emitStringCodec(x, depth)
			}
		}
		// Phase 148: a string-returning call leaves (RAX=ptr, RDX=len);
		// move the pair into the (RDI, RSI) string-value convention.
		if err := b.emitCallValue(x, depth); err != nil {
			return err
		}
		b.e.MovRegReg(RDI, RAX)
		b.e.MovRegReg(RSI, RDX)
		return nil
	case *parser.DotExpr:
		// Phase 150B3b: a string FIELD read is the same (RDI, RSI) pair,
		// loaded from the record area. emitFieldRead owns the kind check, so
		// an int field reaching here is a precise diagnostic rather than a
		// misread pointer pair.
		if _, _, kind, err := b.fieldOf(x); err != nil {
			return err
		} else if kind != KindString {
			return fmt.Errorf("error[K145]: field '%s' is %s, not a string", x.Right, kindName(kind))
		}
		return b.emitFieldRead(x)
	case *parser.SliceExpr:
		return b.emitStrSlice(x)
	case *parser.IndexExpr:
		base, ok := x.Left.(*parser.Identifier)
		if !ok {
			return fmt.Errorf("error[K145]: string index requires an identifier (got %T)", x.Left)
		}
		if b.kinds[base.Name] == KindString {
			// One-byte string view at s.ptr + i
			if err := b.emitExpr(x.Index, depth+1); err != nil {
				return err
			}
			b.e.MovRegReg(RCX, RAX)
			b.e.LoadStack(RBX, b.slots[base.Name])
			b.e.LoadStack(RAX, b.slots[base.Name]+8)
			if err := b.requireRuntimeErrorSite("string index out of range", x.Line); err != nil {
				return err
			}
			b.e.TestRegReg(RCX, RCX)
			badLbl := b.fresh("sidxbad")
			doneLbl := b.fresh("sidxok")
			b.e.Jns(badLbl + "$neg")
			b.e.Jmp(badLbl + "$fail")
			b.e.Mark(badLbl + "$neg")
			b.e.CmpRegReg(RCX, RAX)
			b.e.Jge(badLbl + "$fail")
			b.e.AddRegReg(RBX, RCX)
			b.e.MovRegReg(RDI, RBX)
			b.e.MovRegImm32(RSI, 1)
			b.e.Jmp(doneLbl)
			b.e.Mark(badLbl + "$fail")
			b.rodataRef(RDI, "string index out of range")
			b.e.MovRegImm32(RSI, uint32(len("string index out of range")))
			b.rodataRef(RDX, b.sourceBase())
			b.e.MovRegImm32(RCX, uint32(len(b.sourceBase())))
			b.e.MovRegImm32(R8, uint32(x.Line))
			b.e.Call("karkain_runtime_error")
			b.e.Mark(doneLbl)
			return nil
		}
		if b.kinds[base.Name] != KindStringArray {
			return fmt.Errorf("error[K145]: string index requires a string or string array (got %s)", kindName(b.kinds[base.Name]))
		}
		off, ok := b.slots[base.Name]
		if !ok {
			return fmt.Errorf("error[K145]: undefined identifier '%s'", base.Name)
		}
		if err := b.emitExpr(x.Index, depth+1); err != nil {
			return err
		}
		b.e.MovRegReg(RCX, RAX)       // RCX = i
		b.e.LoadStack(RBX, off)       // RBX = header base
		b.e.LoadStack(RAX, off+8)     // RAX = count
		// Bounds: 0 <= i < count
		if err := b.requireRuntimeErrorSite("string index out of range", x.Line); err != nil {
			return err
		}
		b.e.TestRegReg(RCX, RCX)
		badLbl := b.fresh("sarridxbad")
		doneLbl := b.fresh("sarridxok")
		b.e.Jns(badLbl + "$neg")
		b.e.Jmp(badLbl + "$fail")
		b.e.Mark(badLbl + "$neg")
		b.e.CmpRegReg(RCX, RAX)
		b.e.Jge(badLbl + "$fail")
		// elementAddr = elementsBase + i*16
		b.e.LoadStack(RBX, off)       // RBX = header base (elementsBase at +16? no: header base is heapBase; elementsBase = heapBase+16)
		// Actually header layout: [0]=elementsBase, [8]=count. elementsBase = heapBase+16.
		// We stored header base in slot `off` (heapBase). elementsBase = heapBase+16.
		b.e.AddRegImm32(RBX, 16)     // RBX = elementsBase
		// RBX = elementsBase + i*16 (manual mul since scale 16 unavailable)
		b.e.MovRegReg(R8, RCX)
		b.e.ShlRegImm(R8, 4)         // R8 = i*16
		b.e.AddRegReg(RBX, R8)       // RBX = elementAddr
		b.e.LoadBaseOff(RDI, RBX, 0) // RDI = element ptr
		b.e.LoadBaseOff(RSI, RBX, 8) // RSI = element len
		b.e.Jmp(doneLbl)
		b.e.Mark(badLbl + "$fail")
		b.rodataRef(RDI, "string index out of range")
		b.e.MovRegImm32(RSI, uint32(len("string index out of range")))
		b.rodataRef(RDX, b.sourceBase())
		b.e.MovRegImm32(RCX, uint32(len(b.sourceBase())))
		b.e.MovRegImm32(R8, uint32(x.Line))
		b.e.Call("karkain_runtime_error")
		b.e.Mark(doneLbl)
		return nil
	case *parser.BinaryExpr:
		// Phase 150B: `a + b` on two strings allocates a result in the heap
		// arena and concatenates. Any other operator is a loud K145 ΓÇö there
		// is no implicit int conversion, same rule as the numeric paths.
		if x.Operator != "+" {
			return fmt.Errorf("error[K145]: unsupported string operator '%s' (only + concatenates)", x.Operator)
		}
		return b.emitStrConcat(x, depth)
	default:
		return fmt.Errorf("error[K145]: unsupported string expression %T (literals, variables, concatenation and string calls only)", n)
	}
}

// emitStrSlice lowers `s[a:b]` over a string into a *view*: the result is
// (s.ptr + a, b - a), so no copy and no allocation happen. A missing `b`
// (open-ended `s[a:]`) means "to the end of the string".
//
// Bounds are 0 <= a <= b <= len, checked with a loud Int3 on violation ΓÇö
// the same contract as the array index, rather than a silent clamp.
func (b *Builder) emitStrSlice(x *parser.SliceExpr) error {
	if err := b.emitStr(x.Target, 0); err != nil {
		return err
	}
	// RDI = base, RSI = len. Stage them, then evaluate the bounds.
	base := b.strTemp
	b.e.StoreStack(RDI, base)
	b.e.StoreStack(RSI, base+8)
	// start
	if x.Start == nil {
		b.e.XorRegReg(RAX)
	} else {
		if err := b.emitExpr(x.Start, 0); err != nil {
			return err
		}
	}
	b.e.StoreStack(RAX, base+16)
	// end: absent means len
	if x.End == nil {
		b.e.LoadStack(RAX, base+8)
	} else {
		if err := b.emitExpr(x.End, 0); err != nil {
			return err
		}
	}
	b.e.StoreStack(RAX, base+24)
	badLbl := b.fresh("sl$bad")
	chkLbl := b.fresh("sl$chk")
	// start < 0 -> bad
	b.e.LoadStack(RCX, base+16)
	b.e.TestRegReg(RCX, RCX)
	b.e.Jns(chkLbl)
	b.e.Mark(badLbl)
	b.e.Int3()
	// end > len -> bad
	b.e.Mark(chkLbl)
	b.e.LoadStack(RAX, base+24)
	b.e.CmpRegReg(RAX, RSI) // RSI is still the string length
	b.e.Ja(badLbl)
	// start > end -> bad
	b.e.CmpRegReg(RAX, RCX) // RCX is still the start
	b.e.Jl(badLbl)
	// Result: (base + start, end - start).
	//
	// The length is end - start, NOT len - start. RAX currently holds the
	// end bound (loaded above), so it must be moved into the result
	// register; subtracting start from RSI would yield len - start and
	// silently return the tail of the string to the end.
	b.e.MovRegReg(RSI, RAX)
	b.e.LoadStack(RDI, base)
	b.e.AddRegReg(RDI, RCX)
	b.e.SubRegReg(RSI, RCX)
	return nil
}

// emitStrConcat lowers `left + right` over two strings: allocate
// len(left)+len(right) bytes, copy the left bytes then the right bytes, and
// return the pair in the (RDI, RSI) string convention.
//
// Both operands are evaluated and staged into depth-indexed frame scratch
// slots before the allocation, for the same reason the int path stages its
// operands (Phase 147): the second operand's evaluation must not disturb the
// first, and rsp never moves. The copy is byte-wise because the lengths are
// runtime values ΓÇö a constant-offset load cannot address them. The second
// copy's destination is reached by advancing the destination *pointer* by the
// left length rather than by an indexed displacement, since the SIB disp is a
// compile-time field in every x86-64 memory form.
func (b *Builder) emitStrConcat(x *parser.BinaryExpr, depth int) error {
	lk, err := b.exprKind(x.Left)
	if err != nil {
		return err
	}
	rk, err := b.exprKind(x.Right)
	if err != nil {
		return err
	}
	if lk != KindString || rk != KindString {
		return fmt.Errorf("error[K145]: + needs two strings (got %s and %s)", kindName(lk), kindName(rk))
	}
	if depth >= maxBinDepth {
		return fmt.Errorf("error[K145]: expression nesting exceeds %d binary levels", maxBinDepth)
	}
	// The arena, the alloc helper and this path are all gated on the same
	// pre-pass, so reaching emission without one is an internal
	// inconsistency (a concat site the pre-pass failed to classify). Fail
	// with a real diagnostic rather than emitting a call to an undefined
	// label, which would panic at link time.
	if b.heapSize <= 0 {
		return fmt.Errorf("error[K145]: internal: string concatenation reached emission with no heap arena (the concat pre-pass missed this site)")
	}
	// Phase 152-A: a concat reached from a loop body can run once per
	// iteration, which the compile-time arena size cannot cover -- the same
	// unsoundness push() inside a loop has. Refuse it by name rather than let
	// the program exhaust the arena and trap at an arbitrary iteration. The
	// bound's own proof (scanConcatSites) states the at-most-once assumption
	// this closes.
	if b.concatInLoopFuncs[b.fname] {
		return fmt.Errorf("error[K145]: string concatenation inside a loop is not supported on the native target (the heap arena is sized at compile time, so a repeated concatenation cannot be bounded)")
	}
	// Five staging units per depth: left ptr/len, right ptr/len, and the
	// allocated block. This is a dedicated area (strTemp), not the int
	// path's 8-byte-per-depth bin scratch, which would be overrun.
	base := b.strTemp + depth*5*8
	if err := b.emitStr(x.Left, depth+1); err != nil {
		return err
	}
	b.e.StoreStack(RDI, base)
	b.e.StoreStack(RSI, base+8)
	if err := b.emitStr(x.Right, depth+1); err != nil {
		return err
	}
	b.e.StoreStack(RDI, base+16)
	b.e.StoreStack(RSI, base+24)
	// total = llen + rlen, then alloc(total).
	b.e.LoadStack(RDI, base+8)
	b.e.LoadStack(RSI, base+24)
	b.e.AddRegReg(RDI, RSI)
	b.e.Call("alloc")
	b.e.StoreStack(RAX, base+32)
	// Left half: dst = block.
	b.e.LoadStack(R9, base+32)
	b.e.LoadStack(R8, base)
	b.e.LoadStack(RCX, base+8)
	b.emitByteCopy(R9, R8, RCX)
	// Right half: dst = block + llen, which is the run-time offset the SIB
	// disp field cannot carry.
	b.e.LoadStack(R9, base+32)
	b.e.LoadStack(R8, base+8)
	b.e.AddRegReg(R9, R8)
	b.e.LoadStack(R8, base+16)
	b.e.LoadStack(RCX, base+24)
	b.emitByteCopy(R9, R8, RCX)
	// Result: (RDI = block, RSI = total). The total is recomputed from the
	// two staged lengths rather than reusing RCX, which emitByteCopy leaves
	// holding the loop's exit counter.
	b.e.LoadStack(RDI, base+32)
	b.e.LoadStack(RSI, base+8)
	b.e.LoadStack(RCX, base+24)
	b.e.AddRegReg(RSI, RCX)
	return nil
}

// emitByteCopy copies n bytes from [src] to [dst]. RDX is the index and RBX
// the byte shuttle, so callers must not hold live values in either.
//
// The shuttle is RBX, not R8: every caller stages the SOURCE pointer in R8
// (emitStrConcat and emitPush both do `LoadStack(R8, ...)`), so an R8
// shuttle made the first `movzx r8, [r8+rdx]` overwrite the source pointer
// with the byte just loaded, and every later iteration read from that byte
// value as if it were an address. RBX is callee-saved under both ABIs and
// is not used as an argument or staging register on these paths.
func (b *Builder) emitByteCopy(dst, src, n Reg) {
	loop := b.fresh("cp")
	done := b.fresh("cp$done")
	b.e.XorRegReg(RDX)
	b.e.Mark(loop)
	b.e.CmpRegReg(RDX, n)
	b.e.Jae(done)
	b.e.LoadScaled8(RBX, src, RDX, 1, 0)
	b.e.StoreScaled8(RBX, dst, RDX, 1, 0)
	b.e.IncReg(RDX)
	b.e.Jmp(loop)
	b.e.Mark(done)
}

func (b *Builder) emitBinary(x *parser.BinaryExpr, depth int) error {
	lk, err := b.exprKind(x.Left)
	if err != nil {
		return err
	}
	rk, err := b.exprKind(x.Right)
	if err != nil {
		return err
	}
	// Phase 150A: float arithmetic is a separate SSE-only path. A mixed
	// int+float operand pair is a loud refusal, never an implicit
	// conversion: pkg/codegen's binary_op promotes int to double, but
	// silently doing that here would make `1 + 2.0` type-check on one
	// engine and not the other. No implicit numeric conversions.
	if lk == KindFloat || rk == KindFloat {
		if lk != rk {
			return fmt.Errorf("error[K145]: mixed %s and %s in arithmetic (no implicit numeric conversion)", kindName(lk), kindName(rk))
		}
		return b.emitFloatBinary(x, depth)
	}
	if x.Operator != "+" && x.Operator != "-" && x.Operator != "*" &&
		x.Operator != "==" && x.Operator != "!=" && x.Operator != "<" &&
		x.Operator != "<=" && x.Operator != ">" && x.Operator != ">=" {
		return fmt.Errorf("error[K145]: unsupported operator '%s' (want +, - or *)", x.Operator)
	}
	if depth >= maxBinDepth {
		return fmt.Errorf("error[K145]: expression nesting exceeds %d binary levels", maxBinDepth)
	}
	// Phase 147: stage the left operand through the depth-indexed scratch
	// slot. The old code pushed rax, which moved rsp and shifted every
	// frame-relative slot address ΓÇö the right operand then re-read the
	// left's slot (`add(20,22)` yielded 40). rsp never moves now.
	if err := b.emitExpr(x.Left, depth+1); err != nil {
		return err
	}
	b.e.StoreStack(RAX, b.binTemp+depth*8)
	if err := b.emitExpr(x.Right, depth+1); err != nil {
		return err
	}
	b.e.MovRegReg(RCX, RAX)
	b.e.LoadStack(RAX, b.binTemp+depth*8)
	switch x.Operator {
	case "+":
		b.e.AddRegReg(RAX, RCX)
	case "-":
		b.e.SubRegReg(RAX, RCX)
	case "*":
		b.e.MulRegReg(RAX, RCX)
	default:
		// Comparison as a VALUE: the six relations produce 0 or 1 in RAX.
		// emitCond does the same comparison as a branch; here the result is
		// materialised with two fresh labels so a `return len(s) == 0` works
		// the same way it does on the C backend.
		b.e.CmpRegReg(RAX, RCX)
		trueLbl := b.fresh("cmpt")
		doneLbl := b.fresh("cmpd")
		switch x.Operator {
		case "==":
			b.e.Jz(trueLbl)
		case "!=":
			b.e.Jnz(trueLbl)
		case "<":
			b.e.Jl(trueLbl)
		case "<=":
			b.e.Jle(trueLbl)
		case ">":
			b.e.Jg(trueLbl)
		case ">=":
			b.e.Jge(trueLbl)
		}
		b.e.XorRegReg(RAX)
		b.e.Jmp(doneLbl)
		b.e.Mark(trueLbl)
		b.e.MovRegImm32(RAX, 1)
		b.e.Mark(doneLbl)
	}
	return nil
}

// emitFloatBinary lowers float64 + - * / and leaves the f64 bit pattern in
// RAX, the same one-unit result convention literals and variables use.
// Operands stage through the int path's depth-indexed scratch slot: an XMM
// value is a plain 64-bit pattern, so the existing GP store/load spills it
// and rsp never moves (Phase 147's rule). No register allocator and no
// conversions ΓÇö each step is a single SSE2 scalar instruction.
func (b *Builder) emitFloatBinary(x *parser.BinaryExpr, depth int) error {
	if x.Operator != "+" && x.Operator != "-" && x.Operator != "*" && x.Operator != "/" {
		return fmt.Errorf("error[K145]: unsupported float operator '%s' (want +, -, * or /)", x.Operator)
	}
	if depth >= maxBinDepth {
		return fmt.Errorf("error[K145]: expression nesting exceeds %d binary levels", maxBinDepth)
	}
	if err := b.emitFloat(x.Left, depth+1); err != nil {
		return err
	}
	b.e.StoreStack(RAX, b.binTemp+depth*8)
	if err := b.emitFloat(x.Right, depth+1); err != nil {
		return err
	}
	b.e.MovXmmRegGp(XMM1, RAX) // right -> xmm1
	b.e.LoadStack(RAX, b.binTemp+depth*8)
	b.e.MovXmmRegGp(XMM0, RAX) // left -> xmm0
	switch x.Operator {
	case "+":
		b.e.AddsdXmmXmm(XMM0, XMM1)
	case "-":
		b.e.SubsdXmmXmm(XMM0, XMM1)
	case "*":
		b.e.MulsdXmmXmm(XMM0, XMM1)
	case "/":
		b.emitFloatDiv(XMM0, XMM1)
	}
	b.e.MovGpRegXmm(RAX, XMM0)
	return nil
}

// emitFloatDiv emits num = num / den with Karkain's zero-divisor rule.
// pkg/codegen's binary_op returns 0.0 rather than trapping
// (`r != 0.0 ? l / r : 0.0`), so a zero divisor is short-circuited to a
// positive zero instead of producing an infinity that would poison every
// later step. ucomisd reports ZF=1 for 0.0, -0.0 and NaN ΓÇö all three
// compare unequal to zero in C, so all three take the short-circuit, which
// is exactly the `r != 0.0` guard the C backend writes.
func (b *Builder) emitFloatDiv(num, den XmmReg) {
	dividend := b.fresh("fdiv")
	done := b.fresh("fdivend")
	b.e.XorpdXmmXmm(XMM2, XMM2) // xmm2 = +0.0
	b.e.UcomisdXmmXmm(den, XMM2)
	b.e.Jnz(dividend)
	b.e.XorpdXmmXmm(num, num) // zero divisor -> +0.0
	b.e.Jmp(done)
	b.e.Mark(dividend)
	b.e.DivsdXmmXmm(num, den)
	b.e.Mark(done)
}

// emitSplit lowers split(s, delim) -> string[]. It tokenizes s by any
// character in delim, interns each token in rodata, allocates a string
// array in the heap arena, and returns (heap_ptr, count) in (RDI, RSI).
//
// Array layout in heap:
//   [0]   = elements base ptr (8 bytes)
//   [8]   = element count (8 bytes)
//   [16]  = element 0 ptr (8 bytes)
//   [24]  = element 0 len (8 bytes)
//   ...
//
// Max tokens = len(s) + 1 (safe upper bound), so the arena size is
// 16 + (len(s)+1) * 16 bytes. Computed at runtime from s.len.
// emitSplit lowers split(s, delim) -> string[]. It tokenizes s by any
// character in delim, interns each token in rodata, allocates a string
// array in the heap arena, and returns (heap_ptr, count) in (RDI, RSI).
//
// Array layout in heap:
//   [0]   = elements base ptr (8 bytes)
//   [8]   = element count (8 bytes)
//   [16]  = element 0 ptr (8 bytes)
//   [24]  = element 0 len (8 bytes)
//   ...
//
// Max tokens = len(s) + 1 (safe upper bound), so the arena size is
// 16 + (len(s)+1) * 16 bytes. Computed at runtime from s.len.
func (b *Builder) emitSplit(x *parser.CallExpr, depth int) error {
	return fmt.Errorf("error[K145]: split() is not yet supported on the native target")
}
func (b *Builder) emitHasKey(x *parser.CallExpr, depth int) error {
	if len(x.Args) != 2 {
		return fmt.Errorf("error[K145]: hasKey() takes 2 arguments (got %d)", len(x.Args))
	}
	// hasKey(map, key) -> karkain_hasKey(map_ptr, key_ptr_or_int)
	// Evaluate map arg (string convention: RDI=ptr, RSI=len)
	if err := b.emitStr(x.Args[0], depth); err != nil {
		return err
	}
	b.e.StoreStack(RDI, b.strTemp)     // map.ptr
	b.e.StoreStack(RSI, b.strTemp+8)   // map.len
	// Evaluate key arg
	if err := b.emitExpr(x.Args[1], depth); err != nil {
		return err
	}
	// key is int in RAX
	b.e.LoadStack(RDI, b.strTemp)     // RDI = map.ptr
	b.e.MovRegReg(RSI, RAX)           // RSI = key (int)
	b.e.Call("karkain_hasKey")        // RAX = result (0 or 1)
	// Return as int in RAX (already there)
	return nil
}

// emitMapKeysOf lowers map_keys_of(m) -> string[].
// Returns array of string keys. Implemented via split on a delimited key list.
// For now, refuse by name - map iteration is not yet implemented natively.
func (b *Builder) emitMapKeysOf(x *parser.CallExpr, depth int) error {
	return fmt.Errorf("error[K145]: map_keys_of() is not yet implemented on the native target")
}

func (b *Builder) emitCallValue(x *parser.CallExpr, depth int) error {
	if x.Module != "" || x.IsCFunc {
		return fmt.Errorf("error[K145]: module-qualified and C-interop calls are not supported (call to '%s')", x.Function)
	}
	// Phase 152-B1/Native stdlib: builtin calls that are not user functions.
	if x.Module == "" && !x.IsCFunc {
		switch x.Function {
		case "split", "str_split":
			return b.emitSplit(x, depth)
		case "hasKey":
			return b.emitHasKey(x, depth)
		case "map_keys_of":
			return b.emitMapKeysOf(x, depth)
		}
	}
	fd, ok := b.ftab[x.Function]
	if !ok {
		// Phase 152-A: the capability boundary, checked before the generic
		// undefined-function message so the diagnostic names the boundary.
		if err := nativeCapabilityRefusal(x.Function); err != nil {
			return err
		}
		return fmt.Errorf("error[K145]: undefined function '%s'", x.Function)
	}
	// Phase 148: exact arity (previously unchecked ΓÇö a short call read
	// uninitialized slots, a long one silently dropped arguments).
	if len(x.Args) != len(fd.Params) {
		return fmt.Errorf("error[K145]: call to '%s' has %d args (want %d)", x.Function, len(x.Args), len(fd.Params))
	}
	// Kind check + unit plan: ints and floats take one unit, strings
	// take two; units 0-5 ride argRegs, further units ride the extras
	// area via R10. Phase 150B3b: a record takes ONE unit -- its
	// address -- and passes through the same staging path as an int,
	// so passing a record copies no bytes. Arrays are still not
	// passable (no annotation syntax names them) -- a loud K145, never
	// a miscompile.
	argKind := make([]int, len(x.Args))
	for i, a := range x.Args {
		got, err := b.exprKind(a)
		if err != nil {
			return err
		}
		want := b.paramKind(fd, i)
		if got == KindArray && want != KindArray {
			return fmt.Errorf("error[K145]: array argument for non-array parameter '%s' (call to '%s')", fd.Params[i], x.Function)
		}
		if got != want {
			return fmt.Errorf("error[K145]: %s argument for %s parameter '%s' (call to '%s')", kindName(got), kindName(want), fd.Params[i], x.Function)
		}
		argKind[i] = got
	}
	// Evaluate + stage: register units to the per-arg spill, extras units
	// to the caller-frame extras area. rsp never moves (147's rule).
	// Floats ride RAX as f64 bits, exactly like ints.
	unit := 0
	for i, a := range x.Args {
		if argKind[i] == KindString {
			if err := b.emitStr(a, depth); err != nil {
				return err
			}
			b.stageUnit(i, unit, RDI)
			b.stageUnit(i, unit+1, RSI)
			unit += 2
			continue
		}
		if argKind[i] == KindFloat {
			if err := b.emitFloat(a, depth); err != nil {
				return err
			}
		} else if lit, ok := a.(*parser.StructLiteral); ok && argKind[i] == KindStruct {
			// Phase 150B3b: a record literal built directly for this call.
			// Its field area was reserved by the layout pass against this
			// literal node; the argument value is the area's ADDRESS.
			off, reserved := b.recArgArea[lit]
			if !reserved {
				return fmt.Errorf("error[K145]: internal: record literal argument has no reserved field area (call to '%s')", x.Function)
			}
			if err := b.emitStructArea(off, lit); err != nil {
				return err
			}
			b.e.LeaRegStack(RAX, off+8)
		} else if err := b.emitExpr(a, depth); err != nil {
			return err
		}
		b.stageUnit(i, unit, RAX)
		unit++
	}
	// Load the register units back (extras are already home).
	unit = 0
	for i := range x.Args {
		units := kindUnits(argKind[i])
		for k := 0; k < units; k++ {
			if unit < len(argRegs) {
				b.e.LoadStack(argRegs[unit], b.argTemp(i)+k*8)
			}
			unit++
		}
	}
	if unit > len(argRegs) {
		b.e.LeaRegStack(R10, b.extrasBase)
	}
	if x.Function == "main" {
		b.e.Call("karkain_main")
	} else {
		b.e.Call("fn_" + x.Function)
	}
	return nil
}

// stageUnit homes one evaluated unit: unit < 6 goes to the per-arg spill
// (argTemp(i) is 16 bytes: k selects the low/high half), further units go
// to the caller-frame extras area at the callee-visible extras index.
func (b *Builder) stageUnit(arg, unit int, r Reg) {
	if unit < len(argRegs) {
		off := b.argTemp(arg)
		if r == RSI {
			off += 8
		}
		b.e.StoreStack(r, off)
		return
	}
	b.e.StoreStack(r, b.extrasBase+(unit-len(argRegs))*8)
}

func parseIntLit(s string) int64 {
	v, err := strconv.ParseInt(s, 0, 64)
	if err != nil {
		return 0
	}
	return v
}