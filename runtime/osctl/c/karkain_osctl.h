#ifndef KARKAIN_OSCTL_H
#define KARKAIN_OSCTL_H

// v1.2.34: Portable OS/process control builtins. Covers environment variables,
// filesystem metadata, and process spawn/kill/wait on the C23 path.
// No new link library: Win32 calls live in kernel32 (already linked); POSIX
// uses libc. macOS: all ops work via POSIX; no /proc, so process list is
// enumeration-only via os_process_list (v1.2.19).
// <time.h> is needed on both platforms for time_t/struct tm/strftime and is
// not included by kcc's Windows preamble, so include it unconditionally.
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#ifdef _WIN32
#include <windows.h>
#include <processthreadsapi.h>
#include <fileapi.h>
#include <shellapi.h>
#else
#include <dirent.h>
#include <errno.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/types.h>
#include <sys/wait.h>
#include <unistd.h>
#endif

// Environment
Value karkain_env_get(Value name);
Value karkain_env_set(Value name, Value value);
Value karkain_env_unset(Value name);
Value karkain_env_args(void);

// Filesystem metadata
Value karkain_fs_exists(Value path);
Value karkain_fs_is_dir(Value path);
Value karkain_fs_stat_size(Value path);
Value karkain_fs_stat_mtime(Value path);
Value karkain_fs_mkdir(Value path);
Value karkain_fs_remove(Value path);

// Process control
Value karkain_proc_spawn(Value cmd);
Value karkain_proc_kill(Value pid);
Value karkain_proc_wait(Value pid);

// Signal control (SIGINT=2, SIGTERM=15 on both Win32 CRT and POSIX)
Value karkain_sig_ignore(Value sig);
Value karkain_sig_default(Value sig);
Value karkain_sig_raise(Value sig);

// Portable wall-clock time and pseudo-random numbers (v1.3.0 GA Condition 1).
// Replaces the Windows-only `powershell` shell-outs in std.time / std.random
// so both modules work identically on Win32 and POSIX with no new link library.
// rand() is a non-cryptographic PRNG seeded once from the wall clock.
Value karkain_time_now(void);
Value karkain_time_now_ms(void);
Value karkain_time_format(Value epoch, Value fmt);
Value karkain_time_sleep(Value seconds);
Value karkain_rand_int(Value lo, Value hi);
Value karkain_rand_float(void);

// Portable replacements for the std.system shell-outs (v1.3.0 GA Condition 8).
Value karkain_fs_is_file(Value path);
Value karkain_platform(void);
Value karkain_cwd(void);
Value karkain_temp_dir(void);
Value karkain_fs_rename(Value oldPath, Value newPath);
Value karkain_fs_copy(Value src, Value dst);
Value karkain_exit(Value code);
Value karkain_which(Value cmd);

#endif /* KARKAIN_OSCTL_H */
