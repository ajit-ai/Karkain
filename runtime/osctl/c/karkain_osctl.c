#include "karkain_osctl.h"

#include <ctype.h>
#include <string.h>

static char _karkain_osctl_error[512] = "";

static void karkain_osctl_err(const char *msg) {
    snprintf(_karkain_osctl_error, sizeof(_karkain_osctl_error), "%s", msg ? msg : "osctl failure");
}

/* ---- Environment -------------------------------------------------------- */

Value karkain_env_get(Value name) {
    _karkain_osctl_error[0] = '\0';
    const char *key = name.strVal ? name.strVal : "";
#ifdef _WIN32
    // Convert to wide; use GetEnvironmentVariableW
    int wlen = MultiByteToWideChar(CP_UTF8, 0, key, -1, NULL, 0);
    if (wlen <= 0) { karkain_osctl_err("env_get: bad key encoding"); return make_string(""); }
    wchar_t *wkey = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wkey) { karkain_osctl_err("env_get: out of memory"); return make_string(""); }
    MultiByteToWideChar(CP_UTF8, 0, key, -1, wkey, wlen);
    DWORD sz = GetEnvironmentVariableW(wkey, NULL, 0);
    if (sz == 0) { free(wkey); return make_string(""); }
    wchar_t *wval = (wchar_t *)malloc((size_t)sz * sizeof(wchar_t));
    if (!wval) { free(wkey); karkain_osctl_err("env_get: out of memory"); return make_string(""); }
    GetEnvironmentVariableW(wkey, wval, sz);
    free(wkey);
    char buf[4096];
    int n = WideCharToMultiByte(CP_UTF8, 0, wval, -1, buf, (int)sizeof(buf), NULL, NULL);
    free(wval);
    if (n <= 0) { karkain_osctl_err("env_get: encoding error"); return make_string(""); }
    return make_string(buf);
#else
    const char *v = getenv(key);
    return make_string(v ? v : "");
#endif
}

Value karkain_env_set(Value name, Value value) {
    _karkain_osctl_error[0] = '\0';
    const char *key = name.strVal ? name.strVal : "";
    const char *val = value.strVal ? value.strVal : "";
#ifdef _WIN32
    int wklen = MultiByteToWideChar(CP_UTF8, 0, key, -1, NULL, 0);
    int wvlen = MultiByteToWideChar(CP_UTF8, 0, val, -1, NULL, 0);
    if (wklen <= 0 || wvlen <= 0) { karkain_osctl_err("env_set: encoding error"); return make_int(-1); }
    wchar_t *wk = (wchar_t *)malloc((size_t)wklen * sizeof(wchar_t));
    wchar_t *wv = (wchar_t *)malloc((size_t)wvlen * sizeof(wchar_t));
    if (!wk || !wv) { free(wk); free(wv); karkain_osctl_err("env_set: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, key, -1, wk, wklen);
    MultiByteToWideChar(CP_UTF8, 0, val, -1, wv, wvlen);
    BOOL ok = SetEnvironmentVariableW(wk, wv);
    free(wk); free(wv);
    if (!ok) { karkain_osctl_err("env_set failed"); return make_int(-1); }
    return make_int(0);
#else
    if (setenv(key, val, 1) != 0) { karkain_osctl_err("env_set failed"); return make_int(-1); }
    return make_int(0);
#endif
}

Value karkain_env_unset(Value name) {
    _karkain_osctl_error[0] = '\0';
    const char *key = name.strVal ? name.strVal : "";
#ifdef _WIN32
    int wklen = MultiByteToWideChar(CP_UTF8, 0, key, -1, NULL, 0);
    if (wklen <= 0) { karkain_osctl_err("env_unset: encoding error"); return make_int(-1); }
    wchar_t *wk = (wchar_t *)malloc((size_t)wklen * sizeof(wchar_t));
    if (!wk) { karkain_osctl_err("env_unset: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, key, -1, wk, wklen);
    BOOL ok = SetEnvironmentVariableW(wk, NULL);
    free(wk);
    if (!ok && GetLastError() != ERROR_ENVVAR_NOT_FOUND) {
        karkain_osctl_err("env_unset failed"); return make_int(-1);
    }
    return make_int(0);
#else
    unsetenv(key);
    return make_int(0);
#endif
}

Value karkain_env_args(void) {
    // Returns the program's arguments (excluding argv[0]) as an array of strings.
    _karkain_osctl_error[0] = '\0';
    Value out = make_array();
#ifdef _WIN32
    int argc = 0;
    LPWSTR cmdline = GetCommandLineW();
    LPWSTR *argv = CommandLineToArgvW(cmdline, &argc);
    if (!argv) { karkain_osctl_err("env_args: CommandLineToArgvW failed"); return out; }
    for (int i = 1; i < argc; i++) {
        char buf[4096];
        int n = WideCharToMultiByte(CP_UTF8, 0, argv[i], -1, buf, (int)sizeof(buf), NULL, NULL);
        if (n > 0) array_push(&out, make_string(buf));
    }
    LocalFree(argv);
#else
    // On POSIX, argc/argv are not directly accessible from a library function.
    // We read /proc/self/cmdline when available; otherwise return empty.
    FILE *f = fopen("/proc/self/cmdline", "r");
    if (!f) { return out; }
    char buf[65536];
    size_t total = fread(buf, 1, sizeof(buf) - 1, f);
    fclose(f);
    buf[total] = '\0';
    // Arguments are NUL-separated; skip argv[0]
    size_t i = 0;
    while (i < total && buf[i]) i++; // skip argv[0]
    i++; // skip NUL
    while (i < total) {
        if (buf[i] == '\0') { i++; continue; }
        char *start = buf + i;
        while (i < total && buf[i]) i++;
        array_push(&out, make_string(start));
        i++;
    }
#endif
    return out;
}

/* ---- Filesystem metadata ------------------------------------------------ */

Value karkain_fs_exists(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(-1);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_exists: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    DWORD attr = GetFileAttributesW(wp);
    free(wp);
    return make_int(attr == INVALID_FILE_ATTRIBUTES ? 0 : 1);
#else
    struct stat st;
    return make_int(stat(p, &st) == 0 ? 1 : 0);
#endif
}

Value karkain_fs_is_dir(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(0);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_is_dir: out of memory"); return make_int(0); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    DWORD attr = GetFileAttributesW(wp);
    free(wp);
    if (attr == INVALID_FILE_ATTRIBUTES) return make_int(0);
    return make_int((attr & FILE_ATTRIBUTE_DIRECTORY) ? 1 : 0);
#else
    struct stat st;
    if (stat(p, &st) != 0) return make_int(0);
    return make_int(S_ISDIR(st.st_mode) ? 1 : 0);
#endif
}

Value karkain_fs_stat_size(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(-1);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_stat_size: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    WIN32_FILE_ATTRIBUTE_DATA fad;
    BOOL ok = GetFileAttributesExW(wp, GetFileExInfoStandard, &fad);
    free(wp);
    if (!ok) { karkain_osctl_err("fs_stat_size failed"); return make_int(-1); }
    ULONGLONG sz = ((ULONGLONG)fad.nFileSizeHigh << 32) | fad.nFileSizeLow;
    return make_int((long long)sz);
#else
    struct stat st;
    if (stat(p, &st) != 0) { karkain_osctl_err("fs_stat_size failed"); return make_int(-1); }
    return make_int((long long)st.st_size);
#endif
}

Value karkain_fs_stat_mtime(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(-1);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_stat_mtime: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    WIN32_FILE_ATTRIBUTE_DATA fad;
    BOOL ok = GetFileAttributesExW(wp, GetFileExInfoStandard, &fad);
    free(wp);
    if (!ok) { karkain_osctl_err("fs_stat_mtime failed"); return make_int(-1); }
    // FILETIME: 100ns intervals since 1601-01-01; convert to Unix epoch
    ULONGLONG ft = ((ULONGLONG)fad.ftLastWriteTime.dwHighDateTime << 32) | fad.ftLastWriteTime.dwLowDateTime;
    ULONGLONG unix_epoch_offset = 116444736000000000ULL; // 100ns intervals from 1601 to 1970
    if (ft < unix_epoch_offset) return make_int(0);
    return make_int((long long)((ft - unix_epoch_offset) / 10000000ULL));
#else
    struct stat st;
    if (stat(p, &st) != 0) { karkain_osctl_err("fs_stat_mtime failed"); return make_int(-1); }
    return make_int((long long)st.st_mtime);
#endif
}

Value karkain_fs_mkdir(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(-1);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_mkdir: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    BOOL ok = CreateDirectoryW(wp, NULL);
    free(wp);
    if (!ok && GetLastError() != ERROR_ALREADY_EXISTS) {
        karkain_osctl_err("fs_mkdir failed"); return make_int(-1);
    }
    return make_int(0);
#else
    if (mkdir(p, 0755) != 0 && errno != EEXIST) {
        karkain_osctl_err("fs_mkdir failed"); return make_int(-1);
    }
    return make_int(0);
#endif
}

Value karkain_fs_remove(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, p, -1, NULL, 0);
    if (wlen <= 0) return make_int(-1);
    wchar_t *wp = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wp) { karkain_osctl_err("fs_remove: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, p, -1, wp, wlen);
    // Try file first, then directory
    BOOL ok = DeleteFileW(wp);
    if (!ok) ok = RemoveDirectoryW(wp);
    free(wp);
    if (!ok) { karkain_osctl_err("fs_remove failed"); return make_int(-1); }
    return make_int(0);
#else
    if (unlink(p) != 0) {
        if (rmdir(p) != 0) { karkain_osctl_err("fs_remove failed"); return make_int(-1); }
    }
    return make_int(0);
#endif
}

/* ---- Process control ---------------------------------------------------- */

Value karkain_proc_spawn(Value cmd) {
    // Spawns cmd as a new process (shell-free, argv[0] is cmd).
    // Returns the child PID on success, -1 on failure.
    _karkain_osctl_error[0] = '\0';
    const char *c = cmd.strVal ? cmd.strVal : "";
#ifdef _WIN32
    int wlen = MultiByteToWideChar(CP_UTF8, 0, c, -1, NULL, 0);
    if (wlen <= 0) { karkain_osctl_err("proc_spawn: encoding error"); return make_int(-1); }
    wchar_t *wcmd = (wchar_t *)malloc((size_t)wlen * sizeof(wchar_t));
    if (!wcmd) { karkain_osctl_err("proc_spawn: out of memory"); return make_int(-1); }
    MultiByteToWideChar(CP_UTF8, 0, c, -1, wcmd, wlen);
    STARTUPINFOW si;
    PROCESS_INFORMATION pi;
    memset(&si, 0, sizeof(si));
    si.cb = sizeof(si);
    memset(&pi, 0, sizeof(pi));
    BOOL ok = CreateProcessW(NULL, wcmd, NULL, NULL, FALSE, 0, NULL, NULL, &si, &pi);
    free(wcmd);
    if (!ok) { karkain_osctl_err("proc_spawn: CreateProcess failed"); return make_int(-1); }
    DWORD pid = pi.dwProcessId;
    CloseHandle(pi.hThread);
    CloseHandle(pi.hProcess);
    return make_int((long long)pid);
#else
    pid_t pid = fork();
    if (pid < 0) { karkain_osctl_err("proc_spawn: fork failed"); return make_int(-1); }
    if (pid == 0) {
        // child: exec via sh to handle paths with spaces / shell features
        execlp("sh", "sh", "-c", c, (char *)NULL);
        _exit(127);
    }
    return make_int((long long)pid);
#endif
}

Value karkain_proc_kill(Value pid_val) {
    _karkain_osctl_error[0] = '\0';
    long long pid = pid_val.intVal;
    if (pid <= 0) { karkain_osctl_err("proc_kill: invalid pid"); return make_int(-1); }
#ifdef _WIN32
    HANDLE h = OpenProcess(PROCESS_TERMINATE, FALSE, (DWORD)pid);
    if (!h) { karkain_osctl_err("proc_kill: OpenProcess failed"); return make_int(-1); }
    BOOL ok = TerminateProcess(h, 1);
    CloseHandle(h);
    if (!ok) { karkain_osctl_err("proc_kill: TerminateProcess failed"); return make_int(-1); }
    return make_int(0);
#else
    if (kill((pid_t)pid, SIGTERM) != 0) {
        karkain_osctl_err("proc_kill: kill failed"); return make_int(-1);
    }
    return make_int(0);
#endif
}

Value karkain_proc_wait(Value pid_val) {
    _karkain_osctl_error[0] = '\0';
    long long pid = pid_val.intVal;
    if (pid <= 0) { karkain_osctl_err("proc_wait: invalid pid"); return make_int(-1); }
#ifdef _WIN32
    HANDLE h = OpenProcess(SYNCHRONIZE | PROCESS_QUERY_INFORMATION, FALSE, (DWORD)pid);
    if (!h) { karkain_osctl_err("proc_wait: OpenProcess failed"); return make_int(-1); }
    WaitForSingleObject(h, INFINITE);
    DWORD code = 0;
    GetExitCodeProcess(h, &code);
    CloseHandle(h);
    return make_int((long long)code);
#else
    int status = 0;
    pid_t r = waitpid((pid_t)pid, &status, 0);
    if (r < 0) { karkain_osctl_err("proc_wait: waitpid failed"); return make_int(-1); }
    if (WIFEXITED(status)) return make_int((long long)WEXITSTATUS(status));
    if (WIFSIGNALED(status)) return make_int((long long)(128 + WTERMSIG(status)));
    return make_int(-1);
#endif
}

// --- v1.2.34 follow-up: portable signal control --------------------------
// Only SIGINT (2) and SIGTERM (15) are accepted: both numbers are shared by
// the Win32 CRT and POSIX. SIGKILL/SIGSTOP cannot be handled and are refused.
static int karkain_osctl_valid_sig(long long s) { return s == 2 || s == 15; }

Value karkain_sig_ignore(Value sig) {
    _karkain_osctl_error[0] = '\0';
    if (sig.type != TYPE_INT || !karkain_osctl_valid_sig(sig.intVal)) {
        karkain_osctl_err("sig_ignore: only SIGINT(2) and SIGTERM(15) are supported"); return make_int(-1);
    }
    if (signal((int)sig.intVal, SIG_IGN) == SIG_ERR) {
        karkain_osctl_err("sig_ignore: signal failed"); return make_int(-1);
    }
    return make_int(0);
}

Value karkain_sig_default(Value sig) {
    _karkain_osctl_error[0] = '\0';
    if (sig.type != TYPE_INT || !karkain_osctl_valid_sig(sig.intVal)) {
        karkain_osctl_err("sig_default: only SIGINT(2) and SIGTERM(15) are supported"); return make_int(-1);
    }
    if (signal((int)sig.intVal, SIG_DFL) == SIG_ERR) {
        karkain_osctl_err("sig_default: signal failed"); return make_int(-1);
    }
    return make_int(0);
}

Value karkain_sig_raise(Value sig) {
    _karkain_osctl_error[0] = '\0';
    if (sig.type != TYPE_INT || !karkain_osctl_valid_sig(sig.intVal)) {
        karkain_osctl_err("sig_raise: only SIGINT(2) and SIGTERM(15) are supported"); return make_int(-1);
    }
    if (raise((int)sig.intVal) != 0) {
        karkain_osctl_err("sig_raise: raise failed"); return make_int(-1);
    }
    return make_int(0);
}

/* ---- Wall-clock time and PRNG ------------------------------------------- */

static long long karkain_osctl_unix_ms(void) {
#ifdef _WIN32
    FILETIME ft;
    GetSystemTimeAsFileTime(&ft);
    ULARGE_INTEGER uli;
    uli.LowPart = ft.dwLowDateTime;
    uli.HighPart = ft.dwHighDateTime;
    /* 100ns intervals since 1601-01-01 -> Unix epoch ms */
    return (long long)((uli.QuadPart - 116444736000000000ULL) / 10000ULL);
#else
    struct timespec ts;
    clock_gettime(CLOCK_REALTIME, &ts);
    return (long long)ts.tv_sec * 1000LL + (long long)(ts.tv_nsec / 1000000L);
#endif
}

Value karkain_time_now(void) {
    char buf[64];
    snprintf(buf, sizeof(buf), "%lld", karkain_osctl_unix_ms() / 1000LL);
    return make_string(buf);
}

Value karkain_time_now_ms(void) {
    char buf[64];
    snprintf(buf, sizeof(buf), "%lld", karkain_osctl_unix_ms());
    return make_string(buf);
}

Value karkain_time_format(Value epoch, Value fmt) {
    const char *spec = fmt.strVal ? fmt.strVal : "%Y-%m-%d";
    long long secs = (epoch.type == TYPE_STRING && epoch.strVal) ? atoll(epoch.strVal)
                   : ((epoch.type == TYPE_INT || epoch.type == TYPE_BOOL) ? epoch.intVal
                      : karkain_osctl_unix_ms() / 1000LL);
    time_t t = (time_t)secs;
    struct tm tmv;
#ifdef _WIN32
    /* Win32 CRT (MSVC and MinGW-w64) both use localtime_s(dst, src). */
    if (localtime_s(&tmv, &t) != 0) { karkain_osctl_err("time_format: localtime failed"); return make_string(""); }
#else
    if (!localtime_r(&t, &tmv)) { karkain_osctl_err("time_format: localtime failed"); return make_string(""); }
#endif
    char buf[512];
    if (strftime(buf, sizeof(buf), spec, &tmv) == 0) { karkain_osctl_err("time_format: format failed"); return make_string(""); }
    return make_string(buf);
}

Value karkain_time_sleep(Value seconds) {
    long long s = (seconds.type == TYPE_STRING && seconds.strVal) ? atoll(seconds.strVal)
                : ((seconds.type == TYPE_INT || seconds.type == TYPE_BOOL) ? seconds.intVal : 0);
    if (s < 0) { s = 0; }
#ifdef _WIN32
    if (s > 4294967LL) { s = 4294967LL; }
    Sleep((DWORD)(s * 1000LL));
#else
    sleep((unsigned int)s);
#endif
    return make_int(0);
}

static void karkain_osctl_seed_rand(void) {
    static int seeded = 0;
    if (!seeded) { srand((unsigned int)(karkain_osctl_unix_ms() & 0xFFFFFFFFULL)); seeded = 1; }
}

Value karkain_rand_int(Value lo, Value hi) {
    karkain_osctl_seed_rand();
    long long a = (lo.type == TYPE_STRING && lo.strVal) ? atoll(lo.strVal)
                : ((lo.type == TYPE_INT || lo.type == TYPE_BOOL) ? lo.intVal : 0);
    long long b = (hi.type == TYPE_STRING && hi.strVal) ? atoll(hi.strVal)
                : ((hi.type == TYPE_INT || hi.type == TYPE_BOOL) ? hi.intVal : 0);
    if (b <= a) { return make_int(a); }
    unsigned long long span = (unsigned long long)(b - a) + 1ULL;
    return make_int(a + (long long)(((unsigned long long)rand() * span) / ((unsigned long long)RAND_MAX + 1ULL)));
}

Value karkain_rand_float(void) {
    karkain_osctl_seed_rand();
    return make_float((double)rand() / ((double)RAND_MAX + 1.0));
}

/* ---- Portable std.system replacements ----------------------------------- */

Value karkain_fs_is_file(Value path) {
    _karkain_osctl_error[0] = '\0';
    const char *p = path.strVal ? path.strVal : "";
#ifdef _WIN32
    DWORD attr = GetFileAttributesA(p);
    if (attr == INVALID_FILE_ATTRIBUTES || (attr & FILE_ATTRIBUTE_DIRECTORY)) { return make_int(0); }
    return make_int(1);
#else
    struct stat st;
    if (stat(p, &st) != 0) { return make_int(0); }
    return make_int(S_ISREG(st.st_mode) ? 1 : 0);
#endif
}

Value karkain_platform(void) {
#ifdef _WIN32
    return make_string("Windows");
#elif defined(__APPLE__)
    return make_string("macOS");
#else
    return make_string("Linux");
#endif
}

Value karkain_cwd(void) {
    char buf[4096];
#ifdef _WIN32
    if (!_getcwd(buf, (int)sizeof(buf))) { karkain_osctl_err("cwd failed"); return make_string(""); }
#else
    if (!getcwd(buf, sizeof(buf))) { karkain_osctl_err("cwd failed"); return make_string(""); }
#endif
    return make_string(buf);
}

Value karkain_temp_dir(void) {
    char buf[4096];
#ifdef _WIN32
    DWORD n = GetTempPathA((DWORD)sizeof(buf), buf);
    if (n == 0 || n >= sizeof(buf)) { karkain_osctl_err("temp_dir failed"); return make_string(""); }
#else
    const char *t = getenv("TMPDIR");
    if (t && t[0]) {
        snprintf(buf, sizeof(buf), "%s", t);
    } else {
        snprintf(buf, sizeof(buf), "/tmp");
    }
#endif
    return make_string(buf);
}

Value karkain_fs_rename(Value oldPath, Value newPath) {
    _karkain_osctl_error[0] = '\0';
    const char *a = oldPath.strVal ? oldPath.strVal : "";
    const char *b = newPath.strVal ? newPath.strVal : "";
#ifdef _WIN32
    /* MoveFileExA with REPLACE_EXISTING mirrors PowerShell Move-Item -Force. */
    if (!MoveFileExA(a, b, MOVEFILE_REPLACE_EXISTING)) { karkain_osctl_err("rename failed"); return make_int(-1); }
#else
    if (rename(a, b) != 0) { karkain_osctl_err("rename failed"); return make_int(-1); }
#endif
    return make_int(0);
}

Value karkain_fs_copy(Value src, Value dst) {
    _karkain_osctl_error[0] = '\0';
    const char *a = src.strVal ? src.strVal : "";
    const char *b = dst.strVal ? dst.strVal : "";
    FILE *in = fopen(a, "rb");
    if (!in) { karkain_osctl_err("copy_file: source not found"); return make_int(-1); }
    FILE *out = fopen(b, "wb");
    if (!out) { fclose(in); karkain_osctl_err("copy_file: destination cannot be opened"); return make_int(-1); }
    char buf[8192];
    size_t n;
    while ((n = fread(buf, 1, sizeof(buf), in)) > 0) {
        if (fwrite(buf, 1, n, out) != n) {
            fclose(in); fclose(out);
            karkain_osctl_err("copy_file: write failed"); return make_int(-1);
        }
    }
    int bad = ferror(in);
    fclose(in);
    if (fclose(out) != 0 || bad) { karkain_osctl_err("copy_file: I/O error"); return make_int(-1); }
    return make_int(0);
}

Value karkain_exit(Value code) {
    long long c = (code.type == TYPE_STRING && code.strVal) ? atoll(code.strVal)
                : ((code.type == TYPE_INT || code.type == TYPE_BOOL) ? code.intVal : 0);
    exit((int)c);
    return make_int(0); /* unreachable */
}

Value karkain_which(Value cmd) {
    _karkain_osctl_error[0] = '\0';
    const char *name = cmd.strVal ? cmd.strVal : "";
    if (!name[0]) { return make_string(""); }
    const char *path = getenv("PATH");
    if (!path || !path[0]) { return make_string(""); }
#ifdef _WIN32
    const char sep = ';';
#else
    const char sep = ':';
#endif
    char buf[4096];
    const char *p = path;
    while (*p) {
        const char *end = strchr(p, sep);
        size_t n = end ? (size_t)(end - p) : strlen(p);
        if (n > 0 && n < sizeof(buf) - 64) {
            memcpy(buf, p, n);
            buf[n] = '\0';
            size_t blen = n;
            if (buf[blen - 1] != '/' && buf[blen - 1] != '\\') { buf[blen++] = '/'; }
            snprintf(buf + blen, sizeof(buf) - blen, "%s", name);
#ifdef _WIN32
            DWORD attr = GetFileAttributesA(buf);
            if (attr != INVALID_FILE_ATTRIBUTES && !(attr & FILE_ATTRIBUTE_DIRECTORY)) { return make_string(buf); }
            blen = strlen(buf);
            if (blen + 4 < sizeof(buf)) {
                snprintf(buf + blen, sizeof(buf) - blen, ".exe");
                attr = GetFileAttributesA(buf);
                if (attr != INVALID_FILE_ATTRIBUTES && !(attr & FILE_ATTRIBUTE_DIRECTORY)) { return make_string(buf); }
            }
#else
            if (access(buf, X_OK) == 0) {
                struct stat st;
                if (stat(buf, &st) == 0 && S_ISREG(st.st_mode)) { return make_string(buf); }
            }
#endif
        }
        if (!end) { break; }
        p = end + 1;
    }
    return make_string("");
}
