package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	_ "unsafe"
)

//go:linkname F___pthread_self_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_self_internal
func F___pthread_self_internal(m *base.Module) int32

//go:linkname F_strlen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strlen
func F_strlen(m *base.Module, l0 int32) int32

//go:linkname F___wasi_fd_fdstat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_fd_fdstat_get
func F___wasi_fd_fdstat_get(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_fd_fdstat_set_flags github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_fd_fdstat_set_flags
func F___wasi_fd_fdstat_set_flags(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_fd_readdir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wasi_fd_readdir
func F___wasi_fd_readdir(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F___wasi_fd_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_write
func F___wasi_fd_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_path_filestat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_path_filestat_get
func F___wasi_path_filestat_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_poll_oneoff github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_poll_oneoff
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_sock_send github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_sock_send
func F___wasi_sock_send(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

//go:linkname F___wasi_fd_fdflags_set github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wasi_fd_fdflags_set
func F___wasi_fd_fdflags_set(m *base.Module, l0 int32) int32

//go:linkname F___wasilibc_futex_wait_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wasilibc_futex_wait_wasix
func F___wasilibc_futex_wait_wasix(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F___pthread_setcancelstate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_setcancelstate
func F___pthread_setcancelstate(m *base.Module, l0 int32, l1 int32)

//go:linkname F___timedwait_cp github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___timedwait_cp
func F___timedwait_cp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___pthread_mutex_lock
func F___pthread_mutex_lock(m *base.Module, l0 int32) int32

//go:linkname F___wait github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wait
func F___wait(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___lockfile github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___lockfile
func F___lockfile(m *base.Module, l0 int32) int32

//go:linkname F___lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lock
func F___lock(m *base.Module, l0 int32)

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wcrtomb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wcrtomb
func F_wcrtomb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___letf2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___letf2
func F___letf2(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___multf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___multf3
func F___multf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_frexpl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_frexpl
func F_frexpl(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___addtf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___addtf3
func F___addtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_pop_arg github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pop_arg
func F_pop_arg(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pad github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pad
func F_pad(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vsnprintf
func F_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F_sched_yield github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sched_yield
func F_sched_yield(m *base.Module)

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_sbrk github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sbrk
func F_sbrk(m *base.Module, l0 int32) int32

//go:linkname F_dlmalloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dlmalloc
func F_dlmalloc(m *base.Module, l0 int32) int32

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_aligned_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_aligned_alloc
func F_aligned_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sift github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sift
func F_sift(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_trinkle github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_trinkle
func F_trinkle(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F___muloti4 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___muloti4
func F___muloti4(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F_openat github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_openat
func F_openat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_utime github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_utime
func F_utime(m *base.Module, l0 int32, l1 int32)

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_rename
func F_rename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getenv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_getenv
func F_getenv(m *base.Module, l0 int32) int32

//go:linkname F_strchr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strchr
func F_strchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___fdopen github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___fdopen
func F___fdopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fopen
func F_fopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fflush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fflush
func F_fflush(m *base.Module, l0 int32) int32

//go:linkname F_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fclose
func F_fclose(m *base.Module, l0 int32) int32

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F___wrap_open github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wrap_open
func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_pread
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_posix_memalign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_posix_memalign
func F___wrap_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_munmap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_munmap
func F___wrap_munmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32)

//go:linkname F_logAPIs github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_logAPIs
func F_logAPIs(m *base.Module) int32

//go:linkname F___cxa_allocate_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_allocate_exception
func F___cxa_allocate_exception(m *base.Module, l0 int32) int32

//go:linkname F___cxa_free_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_free_exception
func F___cxa_free_exception(m *base.Module, l0 int32)

//go:linkname F___cxa_throw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___cxa_throw
func F___cxa_throw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_begin_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_begin_catch
func F___cxa_begin_catch(m *base.Module, l0 int32) int32

//go:linkname F___cxa_decrement_exception_refcount github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_decrement_exception_refcount
func F___cxa_decrement_exception_refcount(m *base.Module, l0 int32)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

//go:linkname F__Znwm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Znwm
func F__Znwm(m *base.Module, l0 int32) int32

//go:linkname F__ZnwmRKSt9nothrow_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZnwmRKSt9nothrow_t
func F__ZnwmRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strerror_r github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strerror_r
func F_strerror_r(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___pthread_cond_timedwait github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_cond_timedwait
func F___pthread_cond_timedwait(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___private_cond_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___private_cond_signal
func F___private_cond_signal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_broadcast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pthread_cond_broadcast
func F_pthread_cond_broadcast(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_acquire github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_guard_acquire
func F___cxa_guard_acquire(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_release github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_guard_release
func F___cxa_guard_release(m *base.Module, l0 int32)

//go:linkname F___cxa_guard_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___cxa_guard_abort
func F___cxa_guard_abort(m *base.Module, l0 int32)

//go:linkname F_strtoull github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtoull
func F_strtoull(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strtoll
func F_strtoll(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13runtime_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt13runtime_errorC2EPKc
func F__ZNSt13runtime_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc
func F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_
func F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_
func F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__220__throw_system_errorEiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__220__throw_system_errorEiPKc
func F__ZNSt3__220__throw_system_errorEiPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pthread_mutex_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pthread_mutex_init
func F_pthread_mutex_init(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_mutex_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pthread_mutex_destroy
func F_pthread_mutex_destroy(m *base.Module, l0 int32) int32

//go:linkname F_pthread_cond_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pthread_cond_destroy
func F_pthread_cond_destroy(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variableD2Ev
func F__ZNSt3__218condition_variableD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_pthread_cond_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pthread_cond_signal
func F_pthread_cond_signal(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_trywrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___pthread_rwlock_trywrlock
func F___pthread_rwlock_trywrlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_tryrdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_rwlock_tryrdlock
func F___pthread_rwlock_tryrdlock(m *base.Module, l0 int32) int32

//go:linkname F_clock_nanosleep github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_clock_nanosleep
func F_clock_nanosleep(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt13exception_ptrD2Ev
func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state12__make_readyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__217__assoc_sub_state12__make_readyEv
func F__ZNSt3__217__assoc_sub_state12__make_readyEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__219__thread_local_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__219__thread_local_dataEv
func F__ZNSt3__219__thread_local_dataEv(m *base.Module) int32

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215__thread_structC2Ev
func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__215__thread_struct27__make_ready_at_thread_exitEPNS_17__assoc_sub_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__215__thread_struct27__make_ready_at_thread_exitEPNS_17__assoc_sub_stateE
func F__ZNSt3__215__thread_struct27__make_ready_at_thread_exitEPNS_17__assoc_sub_stateE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_oneEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218condition_variable10notify_oneEv
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager4emitE5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager4emitE5Frame
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev
func F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_
func F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_fcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fcvt
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_my_wildcmp_8bit_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_wildcmp_8bit_impl
func F_my_wildcmp_8bit_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_coll_init_uca github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_coll_init_uca
func F_my_coll_init_uca(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_no_contractions_utf8mb4
func F_my_uca_scanner_next_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_utf16
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_pad_trim_generic github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_pad_trim_generic
func F_my_uca_scanner_next_pad_trim_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_uca_scanner_next_pad_trim_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_scanner_next_pad_trim_utf8mb3
func F_my_uca_scanner_next_pad_trim_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_mb_wc_utf8mb4_quick github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_mb_wc_utf8mb4_quick
func F_my_mb_wc_utf8mb4_quick(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_pad_trim_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_pad_trim_utf16
func F_my_uca_scanner_next_pad_trim_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_strnxfrm_mb_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strnxfrm_mb_internal
func F_my_strnxfrm_mb_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_error_unregister github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_error_unregister
func F_my_error_unregister(m *base.Module, l0 int32, l1 int32)

//go:linkname F_convert_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_convert_dirname
func F_convert_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strend github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strend
func F_strend(m *base.Module, l0 int32) int32

//go:linkname F_my_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_readlink
func F_my_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_is_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_is_symlink
func F_my_is_symlink(m *base.Module, l0 int32) int32

//go:linkname F_my_realpath github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_realpath
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getline github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_getline
func F_getline(m *base.Module, l0 int32) int32

//go:linkname F_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_connect
func F_connect(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_normalize_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_normalize_dirname
func F_normalize_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unpack_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_filename
func F_unpack_filename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unmap_range github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unmap_range
func F_unmap_range(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_init_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_alloc_root
func F_init_alloc_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_alloc_root
func F_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_multi_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_multi_alloc_root
func F_multi_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strdup_root
func F_strdup_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strmake_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake_root
func F_strmake_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lex_string_casedn_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lex_string_casedn_root
func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_mem_root_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mem_root_allocate_dynamic
func F_mem_root_allocate_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_init2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_init2
func F_my_hash_init2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_my_hash_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_hash_free
func F_my_hash_free(m *base.Module, l0 int32)

//go:linkname F_my_hash_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_hash_reset
func F_my_hash_reset(m *base.Module, l0 int32)

//go:linkname F_my_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_hash_search
func F_my_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_insert
func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_iterate
func F_my_hash_iterate(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___pthread_once github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_once
func F___pthread_once(m *base.Module)

//go:linkname F_my_strnncollsp_tis620 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_strnncollsp_tis620
func F_my_strnncollsp_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fstat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fstat
func F_fstat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_dir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_dir
func F_my_dir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_stat
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_open github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_open
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_read
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_get_collation_number github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_get_collation_number
func F_get_collation_number(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_internal_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_internal_charset
func F_get_internal_charset(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

//go:linkname F_my_thread_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_thread_init
func F_my_thread_init(m *base.Module) int32

//go:linkname F_my_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_malloc
func F_my_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_realloc
func F_my_realloc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_free github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_free
func F_my_free(m *base.Module, l0 int32)

//go:linkname F_my_memdup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_memdup
func F_my_memdup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_strndup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_strndup
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_string_metadata_get github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_string_metadata_get
func F_my_string_metadata_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_wc_to_printable_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_wc_to_printable_ex
func F_my_wc_to_printable_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_vsnprintf_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_vsnprintf_ex
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sscanf
func F_sscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_aes_crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_aes_crypt
func F_my_aes_crypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_CheckCertCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_CheckCertCRL
func F_CheckCertCRL(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BufferLoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BufferLoadCRL
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DupCRL_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DupCRL_list
func F_DupCRL_list(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL_Side github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_InitSSL_Side
func F_InitSSL_Side(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_AllocateSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_AllocateSuites
func F_AllocateSuites(m *base.Module, l0 int32) int32

//go:linkname F_InitSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitSuites
func F_InitSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32)

//go:linkname F_AllocateCtxSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocateCtxSuites
func F_AllocateCtxSuites(m *base.Module, l0 int32) int32

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetSSL_CTX github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetSSL_CTX
func F_SetSSL_CTX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_InitHandshakeHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitHandshakeHashes
func F_InitHandshakeHashes(m *base.Module, l0 int32) int32

//go:linkname F_ReinitSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ReinitSSL
func F_ReinitSSL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_AllocKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocKey
func F_AllocKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeAsyncCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_FreeAsyncCtx
func F_FreeAsyncCtx(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_FreeHandshakeResources github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeHandshakeResources
func F_FreeHandshakeResources(m *base.Module, l0 int32)

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_MatchDomainName github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MatchDomainName
func F_MatchDomainName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CopyDecodedName github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_CopyDecodedName
func F_CopyDecodedName(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_CopyDecodedToX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_CopyDecodedToX509
func F_CopyDecodedToX509(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DoCertFatalAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DoCertFatalAlert
func F_DoCertFatalAlert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_DoVerifyCallback github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_DoVerifyCallback
func F_DoVerifyCallback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ProcessPeerCertParse github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ProcessPeerCertParse
func F_ProcessPeerCertParse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ProcessPeerCertsChainCRLCheck github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ProcessPeerCertsChainCRLCheck
func F_ProcessPeerCertsChainCRLCheck(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ReuseKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ReuseKey
func F_ReuseKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ProcessReply github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ProcessReply
func F_ProcessReply(m *base.Module, l0 int32) int32

//go:linkname F_SendChangeCipher github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SendChangeCipher
func F_SendChangeCipher(m *base.Module, l0 int32) int32

//go:linkname F_SendFinished github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendFinished
func F_SendFinished(m *base.Module, l0 int32) int32

//go:linkname F_SendCertificate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SendCertificate
func F_SendCertificate(m *base.Module, l0 int32) int32

//go:linkname F_SendData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendData
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_RetrySendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_RetrySendAlert
func F_RetrySendAlert(m *base.Module, l0 int32) int32

//go:linkname F_ReceiveData github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ReceiveData
func F_ReceiveData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetCipherNameInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetCipherNameInternal
func F_GetCipherNameInternal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetSuitesHashSigAlgo github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetSuitesHashSigAlgo
func F_SetSuitesHashSigAlgo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SendClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendClientHello
func F_SendClientHello(m *base.Module, l0 int32) int32

//go:linkname F_SendClientKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendClientKeyExchange
func F_SendClientKeyExchange(m *base.Module, l0 int32) int32

//go:linkname F_SendCertificateVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SendCertificateVerify
func F_SendCertificateVerify(m *base.Module, l0 int32) int32

//go:linkname F_SetKeysSide github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SetKeysSide
func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_SupportedCurve_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_SupportedCurve_Parse
func F_TLSX_SupportedCurve_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TLSX_UsePointFormat github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_UsePointFormat
func F_TLSX_UsePointFormat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_KeyShare_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_KeyShare_Parse
func F_TLSX_KeyShare_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F_fseek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fseek
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wolfSSL_EVP_CipherInit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherInit
func F_wolfSSL_EVP_CipherInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_free
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_free
func F_wolfSSL_RSA_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_free
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_DH_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_DH_free
func F_wolfSSL_DH_free(m *base.Module, l0 int32)

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_EvpMd2MacType github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_EvpMd2MacType
func F_EvpMd2MacType(m *base.Module, l0 int32) int32

//go:linkname F_ec_point_external_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_external_set
func F_ec_point_external_set(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_RSA_public_encrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_RSA_public_encrypt
func F_wolfSSL_RSA_public_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_RSA_verify_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_verify_mgf
func F_wolfSSL_RSA_verify_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ECC_populate_EVP_PKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ECC_populate_EVP_PKEY
func F_ECC_populate_EVP_PKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_DH_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_DH_new
func F_wolfSSL_DH_new(m *base.Module) int32

//go:linkname F_wolfSSL_RSA_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_new_ex
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EC_KEY_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_LoadDer_ex
func F_wolfSSL_EC_KEY_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_CertManagerNew_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CertManagerNew_ex
func F_wolfSSL_CertManagerNew_ex(m *base.Module, l0 int32) int32

//go:linkname F_CM_VerifyBuffer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CM_VerifyBuffer_ex
func F_CM_VerifyBuffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_CertManagerEnableCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_CertManagerEnableCRL
func F_wolfSSL_CertManagerEnableCRL(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_AddCA github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AddCA
func F_AddCA(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AddSessionToCache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddSessionToCache
func F_AddSessionToCache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfSSL_SetSession github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_SetSession
func F_wolfSSL_SetSession(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_NewSession github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_NewSession
func F_wolfSSL_NewSession(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_new github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_sk_X509_NAME_new
func F_wolfSSL_sk_X509_NAME_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_NAME_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_copy
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_loadX509orX509REQFromPemBio github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_loadX509orX509REQFromPemBio
func F_loadX509orX509REQFromPemBio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_push github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_sk_X509_NAME_push
func F_wolfSSL_sk_X509_NAME_push(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_NAME_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_free
func F_wolfSSL_X509_NAME_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_BIT_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_BIT_STRING_free
func F_wolfSSL_ASN1_BIT_STRING_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_OBJECT_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ASN1_OBJECT_dup
func F_wolfSSL_ASN1_OBJECT_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2txt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_OBJ_obj2txt
func F_wolfSSL_OBJ_obj2txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_dump github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_BIO_dump
func F_wolfSSL_BIO_dump(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_d2i_ASN1_STRING github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_d2i_ASN1_STRING
func F_d2i_ASN1_STRING(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_TIME_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_TIME_to_tm
func F_wolfSSL_ASN1_TIME_to_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_TIME_adj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_ASN1_TIME_adj
func F_wolfSSL_ASN1_TIME_adj(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_asn1_type_free_value github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfssl_asn1_type_free_value
func F_wolfssl_asn1_type_free_value(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetRsaExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SetRsaExternal
func F_SetRsaExternal(m *base.Module, l0 int32) int32

//go:linkname F_wolfssl_read_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_read_bio
func F_wolfssl_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pk_bn_field_print_fp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pk_bn_field_print_fp
func F_pk_bn_field_print_fp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_d2i_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_d2i_PUBKEY
func F_wolfSSL_d2i_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_PEM_read_bio_PrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_PEM_read_bio_PrivateKey
func F_wolfSSL_PEM_read_bio_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_d2i_evp_pkey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2i_evp_pkey
func F_d2i_evp_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_BIO_get_len github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_get_len
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_sk_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_sk_dup
func F_wolfSSL_sk_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_UseSecureRenegotiation github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_UseSecureRenegotiation
func F_wolfSSL_UseSecureRenegotiation(m *base.Module, l0 int32) int32

//go:linkname F_ProcessBufferTryDecode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ProcessBufferTryDecode
func F_ProcessBufferTryDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ssl_set_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ssl_set_bio
func F_ssl_set_bio(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wolfSSL_OPENSSL_init_ssl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_OPENSSL_init_ssl
func F_wolfSSL_OPENSSL_init_ssl(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CTX_get_extra_chain_certs github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_CTX_get_extra_chain_certs
func F_wolfSSL_CTX_get_extra_chain_certs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_EXTENSION_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_EXTENSION_free
func F_wolfSSL_X509_EXTENSION_free(m *base.Module, l0 int32)

//go:linkname F_createExtFromStr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_createExtFromStr
func F_createExtFromStr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_X509NameHash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_X509NameHash
func F_X509NameHash(m *base.Module, l0 int32) int32

//go:linkname F_loadX509orX509REQFromBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_loadX509orX509REQFromBuffer
func F_loadX509orX509REQFromBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_X509_print_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_print_ex
func F_wolfSSL_X509_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_x509_make_der github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfssl_x509_make_der
func F_wolfssl_x509_make_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_NAME_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_NAME_new_ex
func F_wolfSSL_X509_NAME_new_ex(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_NAME_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_X509_NAME_new
func F_wolfSSL_X509_NAME_new(m *base.Module) int32

//go:linkname F_wolfSSL_X509_NAME_add_entry_by_NID github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_add_entry_by_NID
func F_wolfSSL_X509_NAME_add_entry_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wolfSSL_X509_STORE_set_flags github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_STORE_set_flags
func F_wolfSSL_X509_STORE_set_flags(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_STORE_load_locations github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_STORE_load_locations
func F_wolfSSL_X509_STORE_load_locations(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_connect_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_connect_TLSv13
func F_wolfSSL_connect_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_wc_AesSetKeyLocal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesSetKeyLocal
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_AesDecrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesDecrypt_C
func F_AesDecrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_AesCbcEncrypt
func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCtrEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesCtrEncrypt
func F_wc_AesCtrEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesGcmSetIV github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesGcmSetIV
func F_wc_AesGcmSetIV(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SizeASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SizeASN_Items
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetASN_Items
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetASN_Items
func F_GetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_OidFromId github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_OidFromId
func F_OidFromId(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_DecodeRsaPssParams github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DecodeRsaPssParams
func F_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_RsaPublicKeyDecode_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_RsaPublicKeyDecode_ex
func F_wc_RsaPublicKeyDecode_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_CheckPrivateKeyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CheckPrivateKeyCert
func F_wc_CheckPrivateKeyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalEnc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalEnc
func F_ToTraditionalEnc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetName github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetName
func F_GetName(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetFormattedTime github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetFormattedTime
func F_GetFormattedTime(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ValidateDateWithTime github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_ValidateDateWithTime
func F_wc_ValidateDateWithTime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_wc_Time github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Time
func F_wc_Time(m *base.Module, l0 int32) int64

//go:linkname F_DecodeToKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DecodeToKey
func F_DecodeToKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DecodeExtKeyUsage github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DecodeExtKeyUsage
func F_DecodeExtKeyUsage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_DecodeSubtree github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_DecodeSubtree
func F_DecodeSubtree(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CheckCertSignaturePubKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_CheckCertSignaturePubKey
func F_CheckCertSignaturePubKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AllocCopyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_AllocCopyDer
func F_AllocCopyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_EncodeName github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_EncodeName
func F_EncodeName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeAnyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_MakeAnyCert
func F_MakeAnyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_MakeSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MakeSignature
func F_MakeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_BuildEccKeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_BuildEccKeyDer
func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_Base64_Decode github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Base64_Decode
func F_Base64_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DoBase64_Encode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_DoBase64_Encode
func F_DoBase64_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DesSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DesSetKey
func F_DesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wc_Des_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Des_CbcEncrypt
func F_wc_Des_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DesRawProcessBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DesRawProcessBlock
func F_DesRawProcessBlock(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wc_Des_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Des_CbcDecrypt
func F_wc_Des_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Des3_CbcDecrypt
func F_wc_Des3_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F_wc_InitDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitDhKey
func F_wc_InitDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_FreeDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_FreeDhKey
func F_wc_FreeDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_DhAgree_Sync github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_DhAgree_Sync
func F_wc_DhAgree_Sync(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ecc_projective_add_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ecc_projective_add_point
func F__ecc_projective_add_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ecc_map_ex
func F_ecc_map_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ecc_map
func F_ecc_map(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_mulmod_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_mulmod_ex2
func F_wc_ecc_mulmod_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ecc_new_point_h github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_new_point_h
func F_wc_ecc_new_point_h(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_del_point_h github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_ecc_del_point_h
func F_wc_ecc_del_point_h(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_verify_hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_verify_hash_ex
func F_wc_ecc_verify_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_check_key
func F_wc_ecc_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_only github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ed25519_import_private_only
func F_wc_ed25519_import_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ed25519_import_private_key
func F_wc_ed25519_import_private_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_GetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_GetErrorString
func F_wc_GetErrorString(m *base.Module, l0 int32) int32

//go:linkname F_fe_sq github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fe_sq
func F_fe_sq(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fe_add
func F_fe_add(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fe_sub
func F_fe_sub(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_frombytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_frombytes
func F_fe_frombytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_pow22523 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fe_pow22523
func F_fe_pow22523(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_neg github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_neg
func F_fe_neg(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_isnonzero github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_isnonzero
func F_fe_isnonzero(m *base.Module, l0 int32) int32

//go:linkname F_fe_isnegative github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fe_isnegative
func F_fe_isnegative(m *base.Module, l0 int32) int32

//go:linkname F_sc_reduce github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sc_reduce
func F_sc_reduce(m *base.Module, l0 int32)

//go:linkname F_ge_compress_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ge_compress_key
func F_ge_compress_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ge_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_tobytes
func F_ge_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ge_scalarmult_base github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_scalarmult_base
func F_ge_scalarmult_base(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ge_double_scalarmult_vartime github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ge_double_scalarmult_vartime
func F_ge_double_scalarmult_vartime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_HmacSetKey_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacSetKey_ex
func F_wc_HmacSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_HmacFree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_HmacFree
func F_wc_HmacFree(m *base.Module, l0 int32)

//go:linkname F_wc_HmacSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_HmacSetKey
func F_wc_HmacSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_HmacUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacUpdate
func F_wc_HmacUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_HmacKeyHashUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HmacKeyHashUpdate
func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HmacFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HmacFinal
func F_wc_HmacFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_HmacInit github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacInit
func F_wc_HmacInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HKDF_Expand_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Expand_ex
func F_wc_HKDF_Expand_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_RemoveErrorNode github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_RemoveErrorNode
func F_wc_RemoveErrorNode(m *base.Module, l0 int32)

//go:linkname F_WOLFSSL_ERROR_LINE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_WOLFSSL_ERROR_LINE
func F_WOLFSSL_ERROR_LINE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_InitMd5_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitMd5_ex
func F_wc_InitMd5_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Md5Update github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Update
func F_wc_Md5Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Transform_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Transform_1
func F_Transform_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_Md5Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Final
func F_wc_Md5Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_GetSafeContent github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_GetSafeContent
func F_GetSafeContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_rng_new github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_rng_new
func F_wc_rng_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_rng_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_rng_free
func F_wc_rng_free(m *base.Module, l0 int32)

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_FreeRsaKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_FreeRsaKey
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_RsaFunction_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaFunction_ex
func F_wc_RsaFunction_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_RsaPublicEncryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_RsaPublicEncryptEx
func F_RsaPublicEncryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_RsaPrivateDecryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_RsaPrivateDecryptEx
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_InitSha_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha_ex
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha256Final
func F_wc_Sha256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Sha256Final
func F_Sha256Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha224Final
func F_wc_Sha224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha256GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha256GetHash
func F_wc_Sha256GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha512_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitSha512_ex
func F_wc_InitSha512_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Final
func F_wc_Sha512Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Sha512Final
func F_Sha512Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512Free
func F_wc_Sha512Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha512_224Final
func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512_224Free
func F_wc_Sha512_224Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha512_256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha512_256Final
func F_wc_Sha512_256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha384GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha384GetHash
func F_wc_Sha384GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_strdup_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_strdup_ex
func F_wc_strdup_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_CryptKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_CryptKey
func F_wc_CryptKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_wc_HashInit_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashInit_ex
func F_wc_HashInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_export_int github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_export_int
func F_wc_export_int(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_PRF_TLSv1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PRF_TLSv1
func F_wc_PRF_TLSv1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_sp_init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_init
func F_sp_init(m *base.Module, l0 int32) int32

//go:linkname F_sp_init_multi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_init_multi
func F_sp_init_multi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_clear
func F_sp_clear(m *base.Module, l0 int32)

//go:linkname F_sp_forcezero github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_forcezero
func F_sp_forcezero(m *base.Module, l0 int32)

//go:linkname F_sp_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_set
func F_sp_set(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_cmp_d github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_cmp_d
func F_sp_cmp_d(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_sub_d github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_sub_d
func F_sp_sub_d(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_add
func F_sp_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_sub
func F_sp_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_div_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_div_2
func F_sp_div_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__sp_mod
func F__sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mul
func F__sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mulmod
func F__sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_sqr
func F__sp_sqr(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_to_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_to_unsigned_bin
func F_sp_to_unsigned_bin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_2048_sqr_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_2048_sqr_72
func F_sp_2048_sqr_72(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_2048_mod_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_2048_mod_72
func F_sp_2048_mod_72(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_mul_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_2048_mul_72
func F_sp_2048_mul_72(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_mont_reduce_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_mont_reduce_72
func F_sp_2048_mont_reduce_72(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_add_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_2048_add_36
func F_sp_2048_add_36(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_norm_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_2048_norm_36
func F_sp_2048_norm_36(m *base.Module, l0 int32)

//go:linkname F_sp_2048_sqr_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_sqr_36
func F_sp_2048_sqr_36(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_2048_sub_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_2048_sub_72
func F_sp_2048_sub_72(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_add_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_add_72
func F_sp_2048_add_72(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_norm_144 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_norm_144
func F_sp_2048_norm_144(m *base.Module, l0 int32)

//go:linkname F_sp_2048_mul_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_mul_36
func F_sp_2048_mul_36(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_mod_exp_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mod_exp_56
func F_sp_3072_mod_exp_56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_4096_mont_reduce_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mont_reduce_162
func F_sp_4096_mont_reduce_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_sqr_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sqr_81
func F_sp_4096_sqr_81(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_4096_sub_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sub_162
func F_sp_4096_sub_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_add_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_4096_add_162
func F_sp_4096_add_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_norm_324 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_4096_norm_324
func F_sp_4096_norm_324(m *base.Module, l0 int32)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_json_handle_esc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_handle_esc
func F_json_handle_esc(m *base.Module, l0 int32) int32

//go:linkname F_json_read_keyname_chr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_read_keyname_chr
func F_json_read_keyname_chr(m *base.Module, l0 int32) int32

//go:linkname F_json_scan_next github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_scan_next
func F_json_scan_next(m *base.Module, l0 int32) int32

//go:linkname F_json_skip_to_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_skip_to_level
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_level_and_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_json_skip_level_and_count
func F_json_skip_level_and_count(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_skip_key
func F_json_skip_key(m *base.Module, l0 int32) int32

//go:linkname F_strrchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strrchr
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_putchar github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_putchar
func F_putchar(m *base.Module)

//go:linkname F_puts github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_puts
func F_puts(m *base.Module, l0 int32)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_find_type_eol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_type_eol
func F_find_type_eol(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_search_default_file_with_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_search_default_file_with_ext
func F_search_default_file_with_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_getopt_ll_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_ll_limit_value
func F_getopt_ll_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_my_multi_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_seek
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64

//go:linkname F_my_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_write
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_chsize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_chsize
func F_my_chsize(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_my_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_delete
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_create_temp_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_create_temp_file
func F_create_temp_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_open_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_open_cached_file
func F_open_cached_file(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_close_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_close_cached_file
func F_close_cached_file(m *base.Module, l0 int32)

//go:linkname F_my_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pread
func F_my_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_my_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pwrite
func F_my_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_init_io_cache_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_init_io_cache_ext
func F_init_io_cache_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32

//go:linkname F_init_slave_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_init_slave_io_cache
func F_init_slave_io_cache(m *base.Module, l0 int32, l1 int32)

//go:linkname F_end_slave_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_end_slave_io_cache
func F_end_slave_io_cache(m *base.Module, l0 int32)

//go:linkname F_reinit_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_reinit_io_cache
func F_reinit_io_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_b_flush_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_b_flush_io_cache
func F_my_b_flush_io_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__my_b_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__my_b_read
func F__my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_block_write github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_block_write
func F_my_block_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_list_add github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_add
func F_list_add(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_list_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_delete
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_reset_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_reset_tree
func F_reset_tree(m *base.Module, l0 int32)

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_find_key_block github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_find_key_block
func F_find_key_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_unreg_request_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unreg_request_1
func F_unreg_request_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_unlink_hash_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_unlink_hash_1
func F_unlink_hash_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_key_cache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_key_cache_read
func F_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_get_key_cache_statistics github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_get_key_cache_statistics
func F_get_key_cache_statistics(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_prepare_resize_simple_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_prepare_resize_simple_key_cache
func F_prepare_resize_simple_key_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_init_partitioned_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_init_partitioned_key_cache
func F_init_partitioned_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_new
func F__mi_new(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__mi_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_kpointer
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__mi_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_dpointer
func F__mi_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_queue
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_delete_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_queue
func F_delete_queue(m *base.Module, l0 int32)

//go:linkname F_queue_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_queue_insert
func F_queue_insert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_insert_at github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_insert_at
func F_insert_at(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__downheap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__downheap
func F__downheap(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_get_geometry_mbr_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_get_geometry_mbr_1
func F_sp_get_geometry_mbr_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_put_key_in_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_put_key_in_record
func F__mi_put_key_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_read_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_read_cache
func F__mi_read_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_pack
func F__mi_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_unlink_deleted_block_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_unlink_deleted_block_1
func F_unlink_deleted_block_1(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_update_backward_delete_link_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_update_backward_delete_link_1
func F_update_backward_delete_link_1(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F__mi_rec_check github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_check
func F__mi_rec_check(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__mi_calc_blob_length github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_calc_blob_length
func F__mi_calc_blob_length(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_rec_unpack
func F__mi_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_ck_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_ck_write_btree
func F__mi_ck_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_split_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_split_page
func F__mi_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_ft_parse
func F__mi_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ft_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ft_make_key
func F__ft_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_is_stopword github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_is_stopword
func F_is_stopword(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ft_linearize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ft_linearize
func F_ft_linearize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ft_simple_get_word
func F_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ftparser_call_initializer
func F_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_pack_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_pack_get_block_info
func F__mi_pack_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_pack_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_pack_rec_unpack
func F__mi_pack_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thr_multi_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thr_multi_unlock
func F_thr_multi_unlock(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rtree_add_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_rtree_add_key
func F_rtree_add_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_rtree_set_key_mbr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_rtree_set_key_mbr
func F_rtree_set_key_mbr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_rtree_insert_req github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_rtree_insert_req
func F_rtree_insert_req(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_keyseg_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_keyseg_write
func F_mi_keyseg_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_uniquedef_write github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_uniquedef_write
func F_mi_uniquedef_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_create_backup_name github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_create_backup_name
func F_my_create_backup_name(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_my_b_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_printf
func F_my_b_printf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_b_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_b_read
func F_my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_create_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_create_with_symlink
func F_my_create_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_handler_delete_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_handler_delete_with_symlink
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_rprev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_rprev
func F_mi_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_delete_all_rows
func F_mi_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj
func F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_killed_ptr
func F_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_check_print_info
func F_mi_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__mi_report_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_report_crashed
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9ha_myisam4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9ha_myisam4infoEj
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9ha_myisam5checkEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9ha_myisam5checkEP3THDP15st_ha_check_opt
func F__ZN9ha_myisam5checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt
func F__ZN9ha_myisam6repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unlock_lock_and_free_resource github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unlock_lock_and_free_resource
func F_unlock_lock_and_free_resource(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FT_WORD_cmp_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FT_WORD_cmp_2
func F_FT_WORD_cmp_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_initializer
func F_maria_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_trnman_can_read_from github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_trnman_can_read_from
func F_trnman_can_read_from(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_wqueue_release_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wqueue_release_queue
func F_wqueue_release_queue(m *base.Module, l0 int32)

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_unlink_hash_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_unlink_hash_2
func F_unlink_hash_2(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_write_part github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pagecache_write_part
func F_pagecache_write_part(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32

//go:linkname F_flush_pagecache_blocks_with_filter github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pagecache_blocks_with_filter
func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_pagecache_file_set_null_hooks github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pagecache_file_set_null_hooks
func F_pagecache_file_set_null_hooks(m *base.Module, l0 int32)

//go:linkname F__ma_read_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_read_cache
func F__ma_read_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_pack_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_pack_get_block_info
func F__ma_pack_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32

//go:linkname F__ma_unmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unmap_file
func F__ma_unmap_file(m *base.Module, l0 int32)

//go:linkname F_maria_close github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_close
func F_maria_close(m *base.Module, l0 int32) int32

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_bitmap_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_flush
func F__ma_bitmap_flush(m *base.Module, l0 int32) int32

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_find_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_find_tail
func F_find_tail(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_bitmap_get_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_bitmap_get_page_bits
func F__ma_bitmap_get_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_compact_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_compact_keypage
func F__ma_compact_keypage(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ma_rec_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pos
func F__ma_rec_pos(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ma_get_binary_pack_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_get_binary_pack_key
func F__ma_get_binary_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_ft_parse
func F__ma_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_ft_store github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_ft_store
func F__ma_ft_store(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ck_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_ck_write_btree
func F__ma_ck_write_btree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_rtree_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_rtree_real_delete
func F_maria_rtree_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_write_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_write_block_record
func F_write_block_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F_read_long_data2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_read_long_data2
func F_read_long_data2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_scan_init_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_scan_init_block_record
func F__ma_scan_init_block_record(m *base.Module, l0 int32) int32

//go:linkname F__ma_scan_end_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_scan_end_block_record
func F__ma_scan_end_block_record(m *base.Module, l0 int32)

//go:linkname F_extent_to_bitmap_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_extent_to_bitmap_blocks
func F_extent_to_bitmap_blocks(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_get_rowpos_in_head_or_tail_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_rowpos_in_head_or_tail_page
func F_get_rowpos_in_head_or_tail_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_translog_get_last_page_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_get_last_page_addr
func F_translog_get_last_page_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_get_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_get_page
func F_translog_get_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_check_sector_protection github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_check_sector_protection
func F_translog_check_sector_protection(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_read_record_header_from_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_read_record_header_from_buffer
func F_translog_read_record_header_from_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_translog_page_next github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_page_next
func F_translog_page_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_check_skipped_lsn github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_check_skipped_lsn
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)

//go:linkname F_translog_buffer_next github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_buffer_next
func F_translog_buffer_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_create
func F_maria_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ma_update_state_lsns_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_update_state_lsns_sub
func F__ma_update_state_lsns_sub(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_update_state_lsns github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_update_state_lsns
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_changed_now github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed_now
func F__ma_mark_file_changed_now(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_ma_crypt_read github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ma_crypt_read
func F_ma_crypt_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ma_crypt_set_data_pagecache_callbacks github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ma_crypt_set_data_pagecache_callbacks
func F_ma_crypt_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pselect github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pselect
func F_pselect(m *base.Module, l0 int32) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pack
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_write_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_write_dynamic_record_2
func F_write_dynamic_record_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_get_block_info
func F__ma_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_unlink_deleted_block_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_unlink_deleted_block_2
func F_unlink_deleted_block_2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_update_backward_delete_link_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_update_backward_delete_link_2
func F_update_backward_delete_link_2(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F_delete_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_delete_dynamic_record_2
func F_delete_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ma_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_rec_unpack
func F__ma_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_sync_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_sync_table_files
func F__ma_sync_table_files(m *base.Module, l0 int32) int32

//go:linkname F__ma_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_report_error
func F__ma_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F_new_table github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_new_table
func F_new_table(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F_maria_chk_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_chk_key
func F_maria_chk_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_check_page_layout github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_check_page_layout
func F_check_page_layout(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_check_keys_in_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_check_keys_in_record
func F_check_keys_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_sort_key_write_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sort_key_write_2
func F_sort_key_write_2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sort_insert_key_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sort_insert_key_2
func F_sort_insert_key_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_sort_ft_buf_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_sort_ft_buf_flush
func F__ma_sort_ft_buf_flush(m *base.Module, l0 int32) int32

//go:linkname F_maria_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_update_state_info
func F_maria_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ma_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ma_commit
func F_ma_commit(m *base.Module, l0 int32) int32

//go:linkname F_maria_rnext github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_rnext
func F_maria_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_killed_ptr
func F__ma_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_print_info
func F__ma_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_check_print_warning
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8ha_maria4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8ha_maria4infoEj
func F__ZN8ha_maria4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb
func F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPhLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPhLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPhLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__Z15set_current_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15set_current_thdP3THD
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN6StringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6StringD2Ev
func F__ZN6StringD2Ev(m *base.Module, l0 int32)

//go:linkname F_json_escape_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_json_escape_string
func F_json_escape_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17free_embedded_thdP8st_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17free_embedded_thdP8st_mysql
func F__ZL17free_embedded_thdP8st_mysql(m *base.Module, l0 int32)

//go:linkname F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj
func F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Protocol_binary5writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Protocol_binary5writeEv
func F__ZN15Protocol_binary5writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Protocol12net_send_eofEP3THDjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Protocol12net_send_eofEP3THDjj
func F__ZN8Protocol12net_send_eofEP3THDjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_sprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sprintf
func F_sprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_vio_write github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vio_write
func F_vio_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_calc_days_in_year github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_calc_days_in_year
func F_calc_days_in_year(m *base.Module, l0 int32) int32

//go:linkname F_find_body github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_body
func F_find_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_str_to_datetime_or_date_body github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_str_to_datetime_or_date_body
func F_str_to_datetime_or_date_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_calc_daynr github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_calc_daynr
func F_calc_daynr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fmt_usec github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fmt_usec
func F_fmt_usec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_time_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_time_to_str
func F_my_time_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_datetime_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_datetime_to_str
func F_my_datetime_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_number_to_time_only github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_time_only
func F_number_to_time_only(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mysql_query github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mysql_query
func F_mysql_query(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mbsrtowcs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mbsrtowcs
func F_mbsrtowcs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_free_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_free_rows
func F_free_rows(m *base.Module, l0 int32)

//go:linkname F_mysql_store_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_store_result
func F_mysql_store_result(m *base.Module, l0 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_bin2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_bin2decimal
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_decimal_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_decimal_bin_size
func F_decimal_bin_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j
func F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) float64

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx
func F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int32

//go:linkname F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Temporal9Warn_pushD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal9Warn_pushD2Ev
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition
func F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Field_double5storeEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Field_double5storeEd
func F__ZN12Field_double5storeEd(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj
func F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Send_fieldC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Send_fieldC2EP3THDP4Item
func F__ZN10Send_fieldC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string
func F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17set_field_to_nullP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17set_field_to_nullP5Field
func F__Z17set_field_to_nullP5Field(m *base.Module, l0 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Copy_field3setEP5FieldS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Copy_field3setEP5FieldS1_b
func F__ZN10Copy_field3setEP5FieldS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_deflateInit_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateInit_
func F_deflateInit_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deflateInit2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateInit2_
func F_deflateInit2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_deflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateEnd
func F_deflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_deflate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_deflate
func F_deflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__ZN10Sort_costs24compute_merge_sort_costsEP10Sort_paramymb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Sort_costs24compute_merge_sort_costsEP10Sort_paramymb
func F__ZN10Sort_costs24compute_merge_sort_costsEP10Sort_paramymb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32)

//go:linkname F__ZN15Filesort_buffer17alloc_sort_bufferEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Filesort_buffer17alloc_sort_bufferEjj
func F__ZN15Filesort_buffer17alloc_sort_bufferEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Filesort_buffer16free_sort_bufferEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Filesort_buffer16free_sort_bufferEv
func F__ZN15Filesort_buffer16free_sort_bufferEv(m *base.Module, l0 int32)

//go:linkname F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj
func F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL12make_sortkeyP10Sort_paramPhS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL12make_sortkeyP10Sort_paramPhS1_b
func F__ZL12make_sortkeyP10Sort_paramPhS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_
func F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache
func F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i
func F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL10write_keysP10Sort_paramP9SORT_INFOjP11st_io_cacheS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL10write_keysP10Sort_paramP9SORT_INFOjP11st_io_cacheS4_
func F__ZL10write_keysP10Sort_paramP9SORT_INFOjP11st_io_cacheS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Filesort7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Filesort7cleanupEv
func F__ZN8Filesort7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZL10my_b_writeP11st_io_cachePKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10my_b_writeP11st_io_cachePKhm
func F__ZL10my_b_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition13read_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition13read_par_fileEPKc
func F__ZN12ha_partition13read_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partitionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partitionD2Ev
func F__ZN12ha_partitionD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition19create_handler_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition19create_handler_fileEPKc
func F__ZN12ha_partition19create_handler_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z
func F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN12ha_partition17append_row_to_strER6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition17append_row_to_strER6String
func F__ZN12ha_partition17append_row_to_strER6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ha_partition24calculate_key_hash_valueEPP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition24calculate_key_hash_valueEPP5Field
func F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m *base.Module, l0 int32) int64

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer
func F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b
func F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc
func F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN7handler16ha_external_lockEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler16ha_external_lockEP3THDi
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler15ha_keyread_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_keyread_timeEjmyy
func F__ZN7handler15ha_keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

//go:linkname F__ZN7handler11ha_rnd_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler11ha_rnd_nextEPh
func F__ZN7handler11ha_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler10ha_rnd_posEPhS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7handler10ha_rnd_posEPhS0_
func F__ZN7handler10ha_rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler14ha_index_firstEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler14ha_index_firstEPh
func F__ZN7handler14ha_index_firstEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_index_next_sameEPhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler18ha_index_next_sameEPhPKhj
func F__ZN7handler18ha_index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler27ha_was_semi_consistent_readEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler27ha_was_semi_consistent_readEv
func F__ZN7handler27ha_was_semi_consistent_readEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler22ha_rnd_init_with_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler22ha_rnd_init_with_errorEb
func F__ZN7handler22ha_rnd_init_with_errorEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler21update_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler21update_auto_incrementEv
func F__ZN7handler21update_auto_incrementEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler25ha_release_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler25ha_release_auto_incrementEv
func F__ZN7handler25ha_release_auto_incrementEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keym github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18print_keydup_errorP5TABLEP6st_keym
func F__Z18print_keydup_errorP5TABLEP6st_keym(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string5c_ptrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string5c_ptrEv
func F__ZN13Binary_string5c_ptrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11get_dup_keyEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler11get_dup_keyEi
func F__ZN7handler11get_dup_keyEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_end_bulk_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler18ha_end_bulk_insertEv
func F__ZN7handler18ha_end_bulk_insertEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb
func F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb
func F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler31ha_discard_or_import_tablespaceEc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7handler31ha_discard_or_import_tablespaceEc
func F__ZN7handler31ha_discard_or_import_tablespaceEc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info
func F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob
func F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb
func F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19ha_resize_key_cacheP12st_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19ha_resize_key_cacheP12st_key_cache
func F__Z19ha_resize_key_cacheP12st_key_cache(m *base.Module, l0 int32) int32

//go:linkname F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb
func F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK7handler28check_if_updates_are_ignoredEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK7handler28check_if_updates_are_ignoredEPKc
func F__ZNK7handler28check_if_updates_are_ignoredEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb
func F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_handler_index_cond_check github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_handler_index_cond_check
func F_handler_index_cond_check(m *base.Module, l0 int32) int32

//go:linkname F_handler_rowid_filter_check github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_handler_rowid_filter_check
func F_handler_rowid_filter_check(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler8ha_resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_resetEv
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL25long_unique_fields_differP6st_keyPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL25long_unique_fields_differP6st_keyPKh
func F__ZL25long_unique_fields_differP6st_keyPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler17ha_check_overlapsEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler17ha_check_overlapsEPKhS1_
func F__ZN7handler17ha_check_overlapsEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler18prepare_for_modifyEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18prepare_for_modifyEbb
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_delete_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler13ha_delete_rowEPKh
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db
func F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST
func F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pcre2_match_data_free_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pcre2_match_data_free_8
func F_pcre2_match_data_free_8(m *base.Module, l0 int32)

//go:linkname F_compare_opcodes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_compare_opcodes
func F_compare_opcodes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_set_start_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_set_start_bits
func F_set_start_bits(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_find_minlength github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_find_minlength
func F_find_minlength(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_fold_binary github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fold_binary
func F_fold_binary(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_compile_class_juxtaposition github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_compile_class_juxtaposition
func F_compile_class_juxtaposition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_pcre2_code_free_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pcre2_code_free_8
func F_pcre2_code_free_8(m *base.Module, l0 int32)

//go:linkname F__pcre2_check_escape_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__pcre2_check_escape_8
func F__pcre2_check_escape_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_read_repeat_counts github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_read_repeat_counts
func F_read_repeat_counts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_check_lookbehinds github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_check_lookbehinds
func F_check_lookbehinds(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_compile_regex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_compile_regex
func F_compile_regex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_is_anchored github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_is_anchored
func F_is_anchored(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_find_firstassertedcu github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_find_firstassertedcu
func F_find_firstassertedcu(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_is_startline github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_is_startline
func F_is_startline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_get_ucp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_get_ucp
func F_get_ucp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_pcre2_match_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pcre2_match_8
func F_pcre2_match_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_dynstr_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynstr_free
func F_dynstr_free(m *base.Module, l0 int32)

//go:linkname F_dynamic_column_exists_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_dynamic_column_exists_internal
func F_dynamic_column_exists_internal(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item
func F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type
func F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_optimizer8fix_leftEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_in_optimizer8fix_leftEP3THD
func F__ZN17Item_in_optimizer8fix_leftEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Item_cache_strC2EP3THDPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Item_cache_strC2EP3THDPK4Item
func F__ZN14Item_cache_strC2EP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_func_case12reorder_argsEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Item_func_case12reorder_argsEj
func F__ZN14Item_func_case12reorder_argsEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_cond_and20copy_andor_structureEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Item_cond_and20copy_andor_structureEP3THD
func F__ZN13Item_cond_and20copy_andor_structureEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_cond10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_cond10fix_fieldsEP3THDPP4Item
func F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi
func F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEP4Itemij github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Regexp_processor_pcre4execEP4Itemij
func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_equal8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_equal8containsEP5Field
func F__ZN10Item_equal8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_equal5mergeEP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_equal5mergeEP3THDPS_
func F__ZN10Item_equal5mergeEP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb
func F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10Item_equal9get_firstEP13st_join_tableP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_equal9get_firstEP13st_join_tableP4Item
func F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_func_caseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Item_func_caseD2Ev
func F__ZN14Item_func_caseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item13val_str_asciiEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item13val_str_asciiEP6String
func F__ZN4Item13val_str_asciiEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item21val_decimal_from_realEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item21val_decimal_from_realEP10my_decimal
func F__ZN4Item21val_decimal_from_realEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item23val_decimal_from_stringEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item23val_decimal_from_stringEP10my_decimal
func F__ZN4Item23val_decimal_from_stringEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19field_table_or_nullEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4Item19field_table_or_nullEv
func F__ZN4Item19field_table_or_nullEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item11print_valueEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item11print_valueEP6String
func F__ZN4Item11print_valueEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t
func F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4Item19locale_from_val_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item19locale_from_val_strEv
func F__ZN4Item19locale_from_val_strEv(m *base.Module, l0 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Item_splocal12get_variableEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Item_splocal12get_variableEP11sp_rcontext
func F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name
func F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table
func F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_ident5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_ident5printEP6String15enum_query_type
func F__ZN10Item_ident5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Item_field18val_decimal_resultEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field18val_decimal_resultEP10my_decimal
func F__ZN10Item_field18val_decimal_resultEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param11sync_clonesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_param11sync_clonesEv
func F__ZN10Item_param11sync_clonesEv(m *base.Module, l0 int32)

//go:linkname F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej
func F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10Item_param5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param5resetEv
func F__ZN10Item_param5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_param8get_dateEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_param8get_dateEP3THDP13st_mysql_time11date_mode_t
func F__ZN10Item_param8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes
func F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes
func F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex
func F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL16inner_refs_checkP3THDP23Name_resolution_contextS2_P13st_select_lex18enum_parsing_placePP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL16inner_refs_checkP3THDP23Name_resolution_contextS2_P13st_select_lex18enum_parsing_placePP4Item
func F__ZL16inner_refs_checkP3THDP23Name_resolution_contextS2_P13st_select_lex18enum_parsing_placePP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Item_field8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_field8containsEP5Field
func F__ZN10Item_field8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST
func F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string
func F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_intEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func35check_argument_types_can_return_intEjj
func F__ZNK9Item_func35check_argument_types_can_return_intEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func15quick_fix_fieldEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func15quick_fix_fieldEv
func F__ZN9Item_func15quick_fix_fieldEv(m *base.Module, l0 int32)

//go:linkname F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE
func F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_
func F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL
func F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv
func F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type
func F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Item_func_round11fix_arg_intEPK12Type_handlerPK19Type_std_attributesb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Item_func_round11fix_arg_intEPK12Type_handlerPK19Type_std_attributesb
func F__ZN15Item_func_round11fix_arg_intEPK12Type_handlerPK19Type_std_attributesb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN17Item_func_min_max14val_int_nativeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_func_min_max14val_int_nativeEv
func F__ZN17Item_func_min_max14val_int_nativeEv(m *base.Module, l0 int32) int64

//go:linkname F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st
func F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler
func F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE
func F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD
func F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK13ErrConvDQName11lex_cstringEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK13ErrConvDQName11lex_cstringEv
func F__ZNK13ErrConvDQName11lex_cstringEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Item_func_buffer11Transporter16add_point_bufferEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Item_func_buffer11Transporter16add_point_bufferEdd
func F__ZN16Item_func_buffer11Transporter16add_point_bufferEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN24Item_func_spatial_relateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN24Item_func_spatial_relateD2Ev
func F__ZN24Item_func_spatial_relateD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE
func F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_
func F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

//go:linkname F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE
func F__ZNSt3__28ios_base7failureC2EPKcRKNS_10error_codeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F_casemap github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_casemap
func F_casemap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z
func F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIjEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEcT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEcT_PKc
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz
func F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_
func F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i
func F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32)

//go:linkname F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri
func F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)

//go:linkname F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i
func F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIcc11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale5__imp7installINS_7codecvtIcc11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIcc11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDic11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale5__imp7installINS_7codecvtIDic11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDic11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8numpunctIwEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale5__imp7installINS_8numpunctIwEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8numpunctIwEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb0EEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb0EEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb0EEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb1EEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb1EEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_10moneypunctIcLb1EEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb0EEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb0EEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb0EEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb1EEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb1EEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_10moneypunctIwLb1EEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_8time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__imp7installINS_8time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8time_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_8time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8time_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8messagesIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_8messagesIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8messagesIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8messagesIwEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__imp7installINS_8messagesIwEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8messagesIwEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE18__assign_with_sizeB8ne200100IPS3_S8_EEvT_T0_l github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE18__assign_with_sizeB8ne200100IPS3_S8_EEvT_T0_l
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE18__assign_with_sizeB8ne200100IPS3_S8_EEvT_T0_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__27codecvtIwc11__mbstate_tEC2EPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__27codecvtIwc11__mbstate_tEC2EPKcm
func F__ZNSt3__27codecvtIwc11__mbstate_tEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIcLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__217moneypunct_bynameIcLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__217moneypunct_bynameIcLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIcLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__217moneypunct_bynameIcLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__217moneypunct_bynameIcLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIwLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__217moneypunct_bynameIwLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__217moneypunct_bynameIwLb0EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIwLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__217moneypunct_bynameIwLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__217moneypunct_bynameIwLb1EEC2B8ne200100ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIcEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218__time_get_storageIcEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__218__time_get_storageIcEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIwEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__218__time_get_storageIwEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__218__time_get_storageIwEC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__210__time_putC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__210__time_putC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__210__time_putC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi
func F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i
func F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeaSERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26localeaSERKS0_
func F__ZNSt3__26localeaSERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__27codecvtIwc11__mbstate_tEC1Em github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__27codecvtIwc11__mbstate_tEC1Em
func F__ZNSt3__27codecvtIwc11__mbstate_tEC1Em(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__222__libcpp_unique_localeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__222__libcpp_unique_localeD2Ev
func F__ZNSt3__222__libcpp_unique_localeD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct
func F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__215numpunct_bynameIwE6__initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215numpunct_bynameIwE6__initEPKc
func F__ZNSt3__215numpunct_bynameIwE6__initEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_
func F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev
func F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F_processblock_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_processblock_3
func F_processblock_3(m *base.Module, l0 int32, l1 int32)

//go:linkname F_uncompress github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_uncompress
func F_uncompress(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item
func F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_
func F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String
func F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj
func F__ZN3fmt3v126detail15write_codepointILm2EcNS0_14basic_appenderIcEEEET1_S5_cj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_
func F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE
func F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail6bigint12assign_pow10Ei github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3fmt3v126detail6bigint12assign_pow10Ei
func F__ZN3fmt3v126detail6bigint12assign_pow10Ei(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE
func F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE(m *base.Module, l0 int32)

//go:linkname F__ZN12Item_sum_sum10add_helperEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Item_sum_sum10add_helperEb
func F__ZN12Item_sum_sum10add_helperEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN22Item_func_group_concatC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Item_func_group_concatC2EP3THDPS_
func F__ZN22Item_func_group_concatC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm
func F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_
func F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string
func F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String
func F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_
func F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_
func F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Parser_templates4AND2I6ParserNS_3OPTIS1_NS_4OR4CIS1_NS_13OR_CONTAINER4IS1_NS1_6FormatENS1_12Format_flagsENS1_11Prefix_signENS1_26Currency_with_postfix_signENS1_9Format_TMEEENS3_IS1_NS_13OR_CONTAINER2IS1_S8_NS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS0_IS1_NSF_IS1_LSH_262EEENS_4OR3CIS1_NSB_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailESD_EESI_NS0_IS1_NS_4OR2CIS1_NSB_IS1_SM_NS1_12Decimal_tailENS1_4EEEEEEENS0_IS1_NSO_IS1_NSB_IS1_SP_NS1_7IntegerENS1_8FractionEEENS0_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESS_EENS1_15Integer_elementELSH_0ELm1EEENS2_IS1_NSO_IS1_NS_13OR_CONTAINER3IS1_ST_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENST_34pDVCLU_signature_Opt_Fraction_bodyENST_24pDV_Opt_Postfix_currencyEEEEEEES18_EENS2_IS1_NSF_IS1_LSH_265EEEEEEES1D_EENS2_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LSH_83ELSH_256ELSH_258EEEEEEEEES1K_EEEENS0_IS1_NS3_IS1_NS11_IS1_SC_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS0_IS1_NSF_IS1_LSH_263EEENS2_IS1_S1F_EEEENS0_IS1_NSV_IS1_NSW_IS1_NS1_12LS_containerES1P_EENS1G_IS1_NS_16TokenChoiceCond2IS1_LSH_66ELSH_36EEEEELSH_0ELm1EEENS2_IS1_NSO_IS1_NSW_IS1_SM_S1Q_EENS0_IS1_NS1_14Zeros_or_ninesES1T_EES18_EEEEEENS0_IS1_NS1G_IS1_NS1O_4CondEEENS2_IS1_NSO_IS1_NSB_IS1_NS1_20LFlagged_approximateES1P_S1Q_EENSO_IS1_S21_NS0_IS1_S22_NS2_IS1_NSO_IS1_SR_NS0_IS1_NSO_IS1_SU_NS0_IS1_S10_NS2_IS1_NS0_IS1_NS1_22Fraction_pDV_signatureENSV_IS1_NSW_IS1_SX_S13_EENS1_18Fractional_elementELSH_0ELm0EEEEEEEEENST_3pDVEEES1D_EES1D_EEEEEES2I_EENS0_IS1_NSF_IS1_LSH_66EEENS2_IS1_S2O_EEEEEEEEEENS_4AND3IS1_S2I_S1D_NS2_IS1_NS1G_IS1_NS14_4CondEEEEEEEEES1K_EENS1_31Postfix_specific_sign_signatureEEENS0_IS1_NSF_IS1_LSH_257EEENS2_IS1_NSK_IS1_NS11_IS1_NS1_14Format_FM_tailES7_NS1_15Unsigned_formatESD_EENS1G_IS1_NS1H_IS1_LSH_259ELSH_260ELSH_261EEEEENS0_IS1_NSF_IS1_LSH_83EEENS2_IS1_NSO_IS1_NSB_IS1_S36_SC_S9_EENSO_IS1_S1R_NS0_IS1_SJ_S1T_EES30_EES39_EEEEEES33_EEEEEENS2V_IS1_S3A_NS2_IS1_S34_EES3F_EES39_EEEENSF_IS1_LSH_2EEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Parser_templates4AND2I6ParserNS_3OPTIS1_NS_4OR4CIS1_NS_13OR_CONTAINER4IS1_NS1_6FormatENS1_12Format_flagsENS1_11Prefix_signENS1_26Currency_with_postfix_signENS1_9Format_TMEEENS3_IS1_NS_13OR_CONTAINER2IS1_S8_NS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS0_IS1_NSF_IS1_LSH_262EEENS_4OR3CIS1_NSB_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailESD_EESI_NS0_IS1_NS_4OR2CIS1_NSB_IS1_SM_NS1_12Decimal_tailENS1_4EEEEEEENS0_IS1_NSO_IS1_NSB_IS1_SP_NS1_7IntegerENS1_8FractionEEENS0_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESS_EENS1_15Integer_elementELSH_0ELm1EEENS2_IS1_NSO_IS1_NS_13OR_CONTAINER3IS1_ST_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENST_34pDVCLU_signature_Opt_Fraction_bodyENST_24pDV_Opt_Postfix_currencyEEEEEEES18_EENS2_IS1_NSF_IS1_LSH_265EEEEEEES1D_EENS2_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LSH_83ELSH_256ELSH_258EEEEEEEEES1K_EEEENS0_IS1_NS3_IS1_NS11_IS1_SC_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS0_IS1_NSF_IS1_LSH_263EEENS2_IS1_S1F_EEEENS0_IS1_NSV_IS1_NSW_IS1_NS1_12LS_containerES1P_EENS1G_IS1_NS_16TokenChoiceCond2IS1_LSH_66ELSH_36EEEEELSH_0ELm1EEENS2_IS1_NSO_IS1_NSW_IS1_SM_S1Q_EENS0_IS1_NS1_14Zeros_or_ninesES1T_EES18_EEEEEENS0_IS1_NS1G_IS1_NS1O_4CondEEENS2_IS1_NSO_IS1_NSB_IS1_NS1_20LFlagged_approximateES1P_S1Q_EENSO_IS1_S21_NS0_IS1_S22_NS2_IS1_NSO_IS1_SR_NS0_IS1_NSO_IS1_SU_NS0_IS1_S10_NS2_IS1_NS0_IS1_NS1_22Fraction_pDV_signatureENSV_IS1_NSW_IS1_SX_S13_EENS1_18Fractional_elementELSH_0ELm0EEEEEEEEENST_3pDVEEES1D_EES1D_EEEEEES2I_EENS0_IS1_NSF_IS1_LSH_66EEENS2_IS1_S2O_EEEEEEEEEENS_4AND3IS1_S2I_S1D_NS2_IS1_NS1G_IS1_NS14_4CondEEEEEEEEES1K_EENS1_31Postfix_specific_sign_signatureEEENS0_IS1_NSF_IS1_LSH_257EEENS2_IS1_NSK_IS1_NS11_IS1_NS1_14Format_FM_tailES7_NS1_15Unsigned_formatESD_EENS1G_IS1_NS1H_IS1_LSH_259ELSH_260ELSH_261EEEEENS0_IS1_NSF_IS1_LSH_83EEENS2_IS1_NSO_IS1_NSB_IS1_S36_SC_S9_EENSO_IS1_S1R_NS0_IS1_SJ_S1T_EES30_EES39_EEEEEES33_EEEEEENS2V_IS1_S3A_NS2_IS1_S34_EES3F_EES39_EEEENSF_IS1_LSH_2EEEEC2EPS1_
func F__ZN16Parser_templates4AND2I6ParserNS_3OPTIS1_NS_4OR4CIS1_NS_13OR_CONTAINER4IS1_NS1_6FormatENS1_12Format_flagsENS1_11Prefix_signENS1_26Currency_with_postfix_signENS1_9Format_TMEEENS3_IS1_NS_13OR_CONTAINER2IS1_S8_NS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS0_IS1_NSF_IS1_LSH_262EEENS_4OR3CIS1_NSB_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailESD_EESI_NS0_IS1_NS_4OR2CIS1_NSB_IS1_SM_NS1_12Decimal_tailENS1_4EEEEEEENS0_IS1_NSO_IS1_NSB_IS1_SP_NS1_7IntegerENS1_8FractionEEENS0_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESS_EENS1_15Integer_elementELSH_0ELm1EEENS2_IS1_NSO_IS1_NS_13OR_CONTAINER3IS1_ST_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENST_34pDVCLU_signature_Opt_Fraction_bodyENST_24pDV_Opt_Postfix_currencyEEEEEEES18_EENS2_IS1_NSF_IS1_LSH_265EEEEEEES1D_EENS2_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LSH_83ELSH_256ELSH_258EEEEEEEEES1K_EEEENS0_IS1_NS3_IS1_NS11_IS1_SC_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS0_IS1_NSF_IS1_LSH_263EEENS2_IS1_S1F_EEEENS0_IS1_NSV_IS1_NSW_IS1_NS1_12LS_containerES1P_EENS1G_IS1_NS_16TokenChoiceCond2IS1_LSH_66ELSH_36EEEEELSH_0ELm1EEENS2_IS1_NSO_IS1_NSW_IS1_SM_S1Q_EENS0_IS1_NS1_14Zeros_or_ninesES1T_EES18_EEEEEENS0_IS1_NS1G_IS1_NS1O_4CondEEENS2_IS1_NSO_IS1_NSB_IS1_NS1_20LFlagged_approximateES1P_S1Q_EENSO_IS1_S21_NS0_IS1_S22_NS2_IS1_NSO_IS1_SR_NS0_IS1_NSO_IS1_SU_NS0_IS1_S10_NS2_IS1_NS0_IS1_NS1_22Fraction_pDV_signatureENSV_IS1_NSW_IS1_SX_S13_EENS1_18Fractional_elementELSH_0ELm0EEEEEEEEENST_3pDVEEES1D_EES1D_EEEEEES2I_EENS0_IS1_NSF_IS1_LSH_66EEENS2_IS1_S2O_EEEEEEEEEENS_4AND3IS1_S2I_S1D_NS2_IS1_NS1G_IS1_NS14_4CondEEEEEEEEES1K_EENS1_31Postfix_specific_sign_signatureEEENS0_IS1_NSF_IS1_LSH_257EEENS2_IS1_NSK_IS1_NS11_IS1_NS1_14Format_FM_tailES7_NS1_15Unsigned_formatESD_EENS1G_IS1_NS1H_IS1_LSH_259ELSH_260ELSH_261EEEEENS0_IS1_NSF_IS1_LSH_83EEENS2_IS1_NSO_IS1_NSB_IS1_S36_SC_S9_EENSO_IS1_S1R_NS0_IS1_SJ_S1T_EES30_EES39_EEEEEES33_EEEEEENS2V_IS1_S3A_NS2_IS1_S34_EES3F_EES39_EEEENSF_IS1_LSH_2EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK6Parser4Goal5checkERKS_N21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK6Parser4Goal5checkERKS_N21Sql_state_errno_level18enum_warning_levelE
func F__ZNK6Parser4Goal5checkERKS_N21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE
func F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_
func F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL21my_xpath_parse_OrExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21my_xpath_parse_OrExprP11my_xpath_st
func F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__ZL12nodeset2boolP11my_xpath_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL12nodeset2boolP11my_xpath_stP4Item
func F__ZL12nodeset2boolP11my_xpath_stP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12nametestfuncP11my_xpath_stiP4ItemPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL12nametestfuncP11my_xpath_stiP4ItemPKcj
func F__ZL12nametestfuncP11my_xpath_stiP4ItemPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21my_xpath_parse_NCNameP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21my_xpath_parse_NCNameP11my_xpath_st
func F__ZL21my_xpath_parse_NCNameP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F_json_normalize github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_normalize
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb
func F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String
func F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi
func F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17append_json_valueP6StringP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17append_json_valueP6StringP4ItemS0_
func F__ZL17append_json_valueP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL13append_simpleP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13append_simpleP6StringPKcm
func F__ZL13append_simpleP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19append_json_keynameP6StringP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19append_json_keynameP6StringP4ItemS0_
func F__ZL19append_json_keynameP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21compare_nested_objectP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21compare_nested_objectP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array
func F__Z21compare_nested_objectP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_
func F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String
func F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN27Item_func_json_array_appendD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_json_array_appendD2Ev
func F__ZN27Item_func_json_array_appendD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN20Item_func_json_mergeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Item_func_json_mergeD2Ev
func F__ZN20Item_func_json_mergeD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z17mysql_lock_tablesP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17mysql_lock_tablesP3THDPP5TABLEjj
func F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13get_lock_dataP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13get_lock_dataP3THDPP5TABLEjj
func F__Z13get_lock_dataP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD
func F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized
func F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25write_bin_log_start_alterP3THDRbyb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25write_bin_log_start_alterP3THDRbyb
func F__Z25write_bin_log_start_alterP3THDRbyb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD26set_binlog_flags_for_alterEh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD26set_binlog_flags_for_alterEh
func F__ZN3THD26set_binlog_flags_for_alterEh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18check_if_log_tablePK10TABLE_LISTbPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18check_if_log_tablePK10TABLE_LISTbPKc
func F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Query_log_eventD2Ev
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb
func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15binlog_rollbackP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15binlog_rollbackP3THDb
func F__Z15binlog_rollbackP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Event_log15set_write_errorEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log15set_write_errorEP3THDb
func F__ZN9Event_log15set_write_errorEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD29set_binlog_start_alter_seq_noEy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD29set_binlog_start_alter_seq_noEy
func F__ZN3THD29set_binlog_start_alter_seq_noEy(m *base.Module, l0 int32)

//go:linkname F__ZN3THD23binlog_write_table_mapsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD23binlog_write_table_mapsEv
func F__ZN3THD23binlog_write_table_mapsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Rows_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Rows_log_eventD2Ev
func F__ZN14Rows_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Update_rows_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Update_rows_log_eventD2Ev
func F__ZN21Update_rows_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z19append_query_stringPK15charset_info_stP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19append_query_stringPK15charset_info_stP6StringPKcmb
func F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN16Log_event_writer12write_headerEPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_headerEPhm
func F__ZN16Log_event_writer12write_headerEPhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Log_event_writer10write_dataEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Log_event_writer10write_dataEPKhm
func F__ZN16Log_event_writer10write_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type
func F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_set_write_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_net_set_write_timeout
func F_my_net_set_write_timeout(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10SEL_IMERGE11or_sel_treeEP15RANGE_OPT_PARAMP8SEL_TREE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10SEL_IMERGE11or_sel_treeEP15RANGE_OPT_PARAMP8SEL_TREE
func F__ZN10SEL_IMERGE11or_sel_treeEP15RANGE_OPT_PARAMP8SEL_TREE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM
func F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN8SEL_TREEC2EP11st_mem_rootm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8SEL_TREEC2EP11st_mem_rootm
func F__ZN8SEL_TREEC2EP11st_mem_rootm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7SEL_ARG19increment_use_countEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG19increment_use_countEl
func F__ZN7SEL_ARG19increment_use_countEl(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG
func F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10SEL_IMERGE23or_sel_tree_with_checksEP15RANGE_OPT_PARAMjP8SEL_TREEbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10SEL_IMERGE23or_sel_tree_with_checksEP15RANGE_OPT_PARAMjP8SEL_TREEbPb
func F__ZN10SEL_IMERGE23or_sel_tree_with_checksEP15RANGE_OPT_PARAMjP8SEL_TREEbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE
func F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_
func F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM
func F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi
func F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string
func F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Json_writer_object3addEPKcy
func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN17Json_writer_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_writer_arrayD2Ev
func F__ZN17Json_writer_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Json_writer_arrayC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Json_writer_arrayC2EP3THDPKc
func F__ZN17Json_writer_arrayC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_objectC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_objectC2EP3THDPKc
func F__ZN18Json_writer_objectC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Json_writer_object3addEPKcd
func F__ZN18Json_writer_object3addEPKcd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addIjvEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object3addIjvEERS_PKcT_
func F__ZN18Json_writer_object3addIjvEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb
func F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int64, l6 int32) int32

//go:linkname F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb
func F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32

//go:linkname F__ZL24get_best_index_intersectP5PARAMP8SEL_TREEd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL24get_best_index_intersectP5PARAMP8SEL_TREEd
func F__ZL24get_best_index_intersectP5PARAMP8SEL_TREEd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZL23get_best_disjunct_quickP5PARAMbbP10SEL_IMERGEdybb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23get_best_disjunct_quickP5PARAMbbP10SEL_IMERGEdybb
func F__ZL23get_best_disjunct_quickP5PARAMbbP10SEL_IMERGEdybb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int64, l6 int32, l7 int32) int32

//go:linkname F__ZL22get_best_group_min_maxP5PARAMP8SEL_TREEd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL22get_best_group_min_maxP5PARAMP8SEL_TREEd
func F__ZL22get_best_group_min_maxP5PARAMP8SEL_TREEd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcP4Item
func F__ZN18Json_writer_object3addEPKcP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root
func F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM
func F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique
func F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN17Item_func_betweenD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_func_betweenD2Ev
func F__ZN17Item_func_betweenD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2
func F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6
func F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23trace_date_item_rewriteP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23trace_date_item_rewriteP3THDP4ItemS2_
func F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16is_upper_key_colP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL16is_upper_key_colP4Item
func F__ZL16is_upper_key_colP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_
func F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi
func F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field
func F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL20write_escaped_stringP11st_io_cacheP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20write_escaped_stringP11st_io_cacheP19st_mysql_lex_string
func F__ZL20write_escaped_stringP11st_io_cacheP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE
func F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15rr_handle_errorP11READ_RECORDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15rr_handle_errorP11READ_RECORDi
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__Z20throw_bounds_warningP3THDPKcbbx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20throw_bounds_warningP3THDPKcbbx
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb
func F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Gis_read_stream15get_next_numberEPd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15Gis_read_stream15get_next_numberEPd
func F__ZN15Gis_read_stream15get_next_numberEPd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry7as_jsonEP6StringjPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry7as_jsonEP6StringjPPKc
func F__ZN8Geometry7as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Gis_polygon8is_validEPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11Gis_polygon8is_validEPi
func F__ZNK11Gis_polygon8is_validEPi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11Gis_polygon12store_shapesEP23Gcalc_shape_transporter github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11Gis_polygon12store_shapesEP23Gcalc_shape_transporter
func F__ZNK11Gis_polygon12store_shapesEP23Gcalc_shape_transporter(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE
func F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx
func F__ZNK10Sp_handler15db_load_routineEP3THDPK23Database_qualified_namePP7sp_headyRK8Sql_pathRK25st_mysql_const_lex_stringSD_SD_RK14st_sp_chisticsRK6AUTHIDxxP10sp_packageP27Stored_program_creation_ctx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64, l12 int64, l13 int32, l14 int32) int32

//go:linkname F__ZNK7sp_head15sp_returns_typeEP3THDR6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK7sp_head15sp_returns_typeEP3THDR6String
func F__ZNK7sp_head15sp_returns_typeEP3THDR6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name
func F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root
func F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE
func F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head7executeEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7executeEP3THDb
func F__ZN7sp_head7executeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head26is_not_allowed_in_functionEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head26is_not_allowed_in_functionEPKc
func F__ZN7sp_head26is_not_allowed_in_functionEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head16bind_input_paramEP3THDP4ItemjP11sp_rcontextS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head16bind_input_paramEP3THDP4ItemjP11sp_rcontextS5_b
func F__ZN7sp_head16bind_input_paramEP3THDP4ItemjP11sp_rcontextS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_
func F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9backpatchEP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head9backpatchEP8sp_label
func F__ZN7sp_head9backpatchEP8sp_label(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE
func F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string
func F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE
func F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_rcontextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontextD2Ev
func F__ZN11sp_rcontextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list
func F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK19Row_definition_list9deep_copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK19Row_definition_list9deep_copyEP3THD
func F__ZNK19Row_definition_list9deep_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE
func F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition
func F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Row_definition_list17resolve_type_refsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Row_definition_list17resolve_type_refsEP3THD
func F__ZN19Row_definition_list17resolve_type_refsEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontext18expr_event_handlerEP3THD12expr_event_tjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11sp_rcontext18expr_event_handlerEP3THD12expr_event_tjj
func F__ZN11sp_rcontext18expr_event_handlerEP3THD12expr_event_tjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9sp_cursor5closeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9sp_cursor5closeEP3THD
func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item
func F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9sp_cursor7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9sp_cursor7destroyEv
func F__ZN9sp_cursor7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE
func F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Locked_tables_list13reopen_tablesEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list13reopen_tablesEP3THDb
func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function
func F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z12unique_tableP3THDP10TABLE_LISTS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12unique_tableP3THDP10TABLE_LISTS2_j
func F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_
func F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST
func F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z14is_locked_viewP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14is_locked_viewP3THDP10TABLE_LIST
func F__Z14is_locked_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context
func F__ZN5TABLE21vers_switch_partitionEP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej
func F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11lock_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11lock_tablesP3THDP10TABLE_LISTjj
func F__Z11lock_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy
func F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj
func F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt
func F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb
func F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb
func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z12init_ftfuncsP3THDP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12init_ftfuncsP3THDP13st_select_lexb
func F__Z12init_ftfuncsP3THDP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15close_log_tableP3THDP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15close_log_tableP3THDP18Open_tables_backup
func F__Z15close_log_tableP3THDP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28dynamic_column_error_message23enum_dyncol_func_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dynamic_column_error_message23enum_dyncol_func_result
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE12hlindex_openEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE12hlindex_openEj
func F__ZN5TABLE12hlindex_openEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE12hlindex_lockEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE12hlindex_lockEj
func F__ZN5TABLE12hlindex_lockEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj
func F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache16invalidate_tableEP3THDPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache16invalidate_tableEP3THDPhm
func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache10invalidateEP3THDP5TABLEc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache10invalidateEP3THDP5TABLEc
func F__ZN11Query_cache10invalidateEP3THDP5TABLEc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item
func F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselect4walkEM4ItemFbPvES1_h github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Item_subselect4walkEM4ItemFbPvES1_h
func F__ZN14Item_subselect4walkEM4ItemFbPvES1_h(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_subselect5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_subselect5printEP6String15enum_query_type
func F__ZN14Item_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN24Item_singlerow_subselect5storeEjP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN24Item_singlerow_subselect5storeEjP4Item
func F__ZN24Item_singlerow_subselect5storeEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN
func F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN
func F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN31subselect_uniquesubquery_engine10scan_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN31subselect_uniquesubquery_engine10scan_tableEv
func F__ZN31subselect_uniquesubquery_engine10scan_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THDC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THDC2Eybb
func F__ZN3THDC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3THD4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD4initEv
func F__ZN3THD4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thd_calloc
func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_thd_strdup
func F_thd_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD16init_for_queriesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD16init_for_queriesEv
func F__ZN3THD16init_for_queriesEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD6set_dbEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD6set_dbEPK25st_mysql_const_lex_string
func F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THDD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THDD2Ev
func F__ZN3THDD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD12killed_errnoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD12killed_errnoEv
func F__ZN3THD12killed_errnoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD19cleanup_after_queryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD19cleanup_after_queryEv
func F__ZN3THD19cleanup_after_queryEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD21give_protection_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD21give_protection_errorEv
func F__ZN3THD21give_protection_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD23make_explain_field_listER4ListI4ItemEhb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD23make_explain_field_listER4ListI4ItemEhb
func F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj
func F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11select_send9send_dataER4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11select_send9send_dataER4ListI4ItemE
func F__ZN11select_send9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD19push_final_warningsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD19push_final_warningsEv
func F__ZN3THD19push_final_warningsEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD12get_variableERK16sp_rcontext_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD12get_variableERK16sp_rcontext_addr
func F__ZN3THD12get_variableERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_progress_next_stage github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_progress_next_stage
func F_thd_progress_next_stage(m *base.Module, l0 int32)

//go:linkname F__Z9reset_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9reset_thdP3THD
func F__Z9reset_thdP3THD(m *base.Module, l0 int32)

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD41commit_whole_transaction_and_close_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD41commit_whole_transaction_and_close_tablesEv
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15start_new_transC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15start_new_transC2EP3THD
func F__ZN15start_new_transC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD21decide_logging_formatEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD21decide_logging_formatEP10TABLE_LIST
func F__ZN3THD21decide_logging_formatEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh
func F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN3THD21issue_unsafe_warningsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21issue_unsafe_warningsEv
func F__ZN3THD21issue_unsafe_warningsEv(m *base.Module, l0 int32)

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string
func F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z8cdestroyP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8cdestroyP18Server_side_cursor
func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32)

//go:linkname F__Z11load_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11load_db_optP3THDPKcP23Schema_specification_st
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL9put_dboptPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL9put_dboptPKcP23Schema_specification_st
func F__ZL9put_dboptPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24get_default_db_collationP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24get_default_db_collationP3THDPKc
func F__Z24get_default_db_collationP3THDPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b
func F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc
func F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16rm_dir_w_symlinkPKcc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16rm_dir_w_symlinkPKcc
func F__Z16rm_dir_w_symlinkPKcc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN16Diagnostics_area16set_error_statusEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area16set_error_statusEj
func F__ZN16Diagnostics_area16set_error_statusEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12Warning_infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Warning_infoD2Ev
func F__ZN12Warning_infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST
func F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb
func F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST
func F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_
func F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z23vers_insert_history_rowP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23vers_insert_history_rowP5TABLE
func F__Z23vers_insert_history_rowP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Write_record11on_ha_errorEi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Write_record11on_ha_errorEi
func F__ZN12Write_record11on_ha_errorEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13select_insert14send_ok_packetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13select_insert14send_ok_packetEv
func F__ZN13select_insert14send_ok_packetEv(m *base.Module, l0 int32)

//go:linkname F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st
func F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t
func F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_
func F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident
func F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type
func F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type
func F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list
func F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query
func F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex14handle_derivedEP3LEXj
func F__ZN13st_select_lex14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb
func F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE
func F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_
func F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_31Hint_param_table_list_containerENS1_16Hint_param_tableELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_31Hint_param_table_list_containerENS1_16Hint_param_tableELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_
func F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_31Hint_param_table_list_containerENS1_16Hint_param_tableELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_32Semijoin_strategy_list_containerENS1_17Semijoin_strategyELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_32Semijoin_strategy_list_containerENS1_17Semijoin_strategyELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_
func F__ZN16Parser_templates4LISTI21Optimizer_hint_parserNS1_32Semijoin_strategy_list_containerENS1_17Semijoin_strategyELN24Optimizer_hint_tokenizer7TokenIDE44ELm0EEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9base_list4copyEPKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9base_list4copyEPKS_P11st_mem_root
func F__ZN9base_list4copyEPKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9READ_INFO20find_start_of_fieldsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9READ_INFO20find_start_of_fieldsEv
func F__ZN9READ_INFO20find_start_of_fieldsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL20check_directed_cycleP3THDP9table_posS2_jj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20check_directed_cycleP3THDP9table_posS2_jj
func F__ZL20check_directed_cycleP3THDP9table_posS2_jj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi
func F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b
func F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__Z10free_itemsP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10free_itemsP4Item
func F__Z10free_itemsP4Item(m *base.Module, l0 int32)

//go:linkname F__Z13cleanup_itemsP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13cleanup_itemsP4Item
func F__Z13cleanup_itemsP4Item(m *base.Module, l0 int32)

//go:linkname F__Z15insert_precheckP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15insert_precheckP3THDP10TABLE_LIST
func F__Z15insert_precheckP3THDP10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string
func F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19get_default_definerP3THDP8LEX_USERb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19get_default_definerP3THDP8LEX_USERb
func F__Z19get_default_definerP3THDP8LEX_USERb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z21create_partition_namePcmPKcS1_jb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_partition_namePcmPKcS1_jb
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j
func F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL16get_part_id_hashjP4ItemPjPx github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16get_part_id_hashjP4ItemPjPx
func F__ZL16get_part_id_hashjP4ItemPjPx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_do_rotate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_rotate
func F_do_rotate(m *base.Module, l0 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi
func F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL13find_bookmarkPKcS0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL13find_bookmarkPKcS0_i
func F__ZL13find_bookmarkPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12find_sys_varP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12find_sys_varP3THDPKcmbb
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14send_prep_stmtP18Prepared_statementj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL14send_prep_stmtP18Prepared_statementj
func F__ZL14send_prep_stmtP18Prepared_statementj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Prepared_statement9reprepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Prepared_statement9reprepareEv
func F__ZN18Prepared_statement9reprepareEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor
func F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13st_join_table12preread_initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table12preread_initEv
func F__ZN13st_join_table12preread_initEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit
func F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN10exec_innerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4JOIN10exec_innerEv
func F__ZN4JOIN10exec_innerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL15test_if_subpartP8st_orderS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15test_if_subpartP8st_orderS0_
func F__ZL15test_if_subpartP8st_orderS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb
func F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b
func F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12remove_constP4JOINP8st_orderP4ItembPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12remove_constP4JOINP8st_orderP4ItembPb
func F__ZL12remove_constP4JOINP8st_orderP4ItembPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE
func F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL31substitute_for_best_equal_fieldP3THDP13st_join_tableP4ItemP10COND_EQUALPvb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL31substitute_for_best_equal_fieldP3THDP13st_join_tableP4ItemP10COND_EQUALPvb
func F__ZL31substitute_for_best_equal_fieldP3THDP13st_join_tableP4ItemP10COND_EQUALPvb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL16make_join_selectP4JOINP10SQL_SELECTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16make_join_selectP4JOINP10SQL_SELECTP4Item
func F__ZL16make_join_selectP4JOINP10SQL_SELECTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26list_contains_unique_indexP5TABLEPFbP5FieldPvES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26list_contains_unique_indexP5TABLEPFbP5FieldPvES3_
func F__ZL26list_contains_unique_indexP5TABLEPFbP5FieldPvES3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23test_if_skip_sort_orderP13st_join_tableP8st_orderybPK6BitmapILj64EEPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL23test_if_skip_sort_orderP13st_join_tableP8st_orderybPK6BitmapILj64EEPb
func F__ZL23test_if_skip_sort_orderP13st_join_tableP8st_orderybPK6BitmapILj64EEPb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order
func F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_join_table29is_using_agg_loose_index_scanEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_join_table29is_using_agg_loose_index_scanEv
func F__ZN13st_join_table29is_using_agg_loose_index_scanEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby
func F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object14add_table_nameEPK13st_join_table
func F__ZN18Json_writer_object14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4JOIN26create_postjoin_aggr_tableEP13st_join_tableP4ListI4ItemEP8st_orderbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4JOIN26create_postjoin_aggr_tableEP13st_join_tableP4ListI4ItemEP8st_orderbbb
func F__ZN4JOIN26create_postjoin_aggr_tableEP13st_join_tableP4ListI4ItemEP8st_orderbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL24change_to_use_tmp_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_ES7_jS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL24change_to_use_tmp_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_ES7_jS7_
func F__ZL24change_to_use_tmp_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_ES7_jS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN4JOIN24add_having_as_table_condEP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4JOIN24add_having_as_table_condEP13st_join_table
func F__ZN4JOIN24add_having_as_table_condEP13st_join_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order
func F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17make_group_fieldsP4JOINS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17make_group_fieldsP4JOINS0_
func F__ZL17make_group_fieldsP4JOINS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb
func F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17setup_copy_fieldsP3THDP15TMP_TABLE_PARAM20Bounds_checked_arrayIP4ItemER4ListIS4_ES9_jS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17setup_copy_fieldsP3THDP15TMP_TABLE_PARAM20Bounds_checked_arrayIP4ItemER4ListIS4_ES9_jS9_
func F__Z17setup_copy_fieldsP3THDP15TMP_TABLE_PARAM20Bounds_checked_arrayIP4ItemER4ListIS4_ES9_jS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN22free_pushdown_handlersER4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN22free_pushdown_handlersER4ListI10TABLE_LISTE
func F__ZN4JOIN22free_pushdown_handlersER4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj
func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__ZN13st_join_table16make_scan_filterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_join_table16make_scan_filterEv
func F__ZN13st_join_table16make_scan_filterEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST13is_active_sjmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_active_sjmEv
func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14open_tmp_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_tmp_tableP5TABLE
func F__Z14open_tmp_tableP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z18error_if_full_joinP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18error_if_full_joinP4JOIN
func F__Z18error_if_full_joinP4JOIN(m *base.Module, l0 int32) int32

//go:linkname F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj
func F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb
func F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj
func F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17Virtual_tmp_tablenwEmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Virtual_tmp_tablenwEmP3THD
func F__ZN17Virtual_tmp_tablenwEmP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Virtual_tmp_table4openEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Virtual_tmp_table4openEv
func F__ZN17Virtual_tmp_table4openEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN5clearEPy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN5clearEPy
func F__ZN4JOIN5clearEPy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__Z10copy_funcsPP4ItemPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10copy_funcsPP4ItemPK3THD
func F__Z10copy_funcsPP4ItemPK3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11test_if_refP4ItemP10Item_fieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11test_if_refP4ItemP10Item_fieldS0_
func F__Z11test_if_refP4ItemP10Item_fieldS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex5printEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex5printEP3THDP6String15enum_query_type
func F__ZN13st_select_lex5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4JOIN13change_resultEP13select_resultS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4JOIN13change_resultEP13select_resultS1_
func F__ZN4JOIN13change_resultEP13select_resultS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values
func F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z33db_name_is_in_ignore_db_dirs_listPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z33db_name_is_in_ignore_db_dirs_listPKc
func F__Z33db_name_is_in_ignore_db_dirs_listPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z18view_store_optionsP3THDP10TABLE_LISTP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18view_store_optionsP3THDP10TABLE_LISTP6String
func F__Z18view_store_optionsP3THDP10TABLE_LISTP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name
func F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29get_quote_char_for_identifierP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29get_quote_char_for_identifierP3THDPKcm
func F__Z29get_quote_char_for_identifierP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc
func F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN25select_result_text_buffer10append_rowER4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN25select_result_text_buffer10append_rowER4ListI4ItemEb
func F__ZN25select_result_text_buffer10append_rowER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST
func F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb
func F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19TABLE_STATISTICS_CBD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19TABLE_STATISTICS_CBD2Ev
func F__ZN19TABLE_STATISTICS_CBD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL16open_stat_tablesP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16open_stat_tablesP3THDP10TABLE_LISTb
func F__ZL16open_stat_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Stat_table9find_statEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10Stat_table9find_statEv
func F__ZN10Stat_table9find_statEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Column_stat13update_columnEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Column_stat13update_columnEP25st_mysql_const_lex_string
func F__ZN11Column_stat13update_columnEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_
func F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN13Binary_string10real_allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string10real_allocEm
func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string11realloc_rawEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string11realloc_rawEm
func F__ZN13Binary_string11realloc_rawEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String7set_intExbPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String7set_intExbPK15charset_info_st
func F__ZN6String7set_intExbPK15charset_info_st(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type
func F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj
func F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN13Binary_string4copyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string4copyEv
func F__ZN13Binary_string4copyEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Binary_string4copyERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Binary_string4copyERKS_
func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string4copyEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Binary_string4copyEPKcm
func F__ZN13Binary_string4copyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string12copy_or_moveEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string12copy_or_moveEPKcm
func F__ZN13Binary_string12copy_or_moveEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st
func F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String20append_parenthesizedEli github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String20append_parenthesizedEli
func F__ZN6String20append_parenthesizedEli(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String23append_for_single_quoteEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String23append_for_single_quoteEPKcm
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK6String5printEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK6String5printEPS_
func F__ZNK6String5printEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21tablename_to_filenamePKcPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21tablename_to_filenamePKcPcm
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc
func F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i
func F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb
func F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb
func F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes
func F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE
func F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m *base.Module, l0 int32)

//go:linkname F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc
func F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string
func F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32

//go:linkname F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx
func F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL36check_auto_increment_lower_than_nextP3THDPK14HA_CREATE_INFOP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL36check_auto_increment_lower_than_nextP3THDPK14HA_CREATE_INFOP5TABLE
func F__ZL36check_auto_increment_lower_than_nextP3THDPK14HA_CREATE_INFOP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL23notify_tabledef_changedP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23notify_tabledef_changedP10TABLE_LIST
func F__ZL23notify_tabledef_changedP10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob
func F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14create_ddl_logv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14create_ddl_logv
func F__ZL14create_ddl_logv(m *base.Module) int32

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23ddl_log_increment_phasej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23ddl_log_increment_phasej
func F__Z23ddl_log_increment_phasej(m *base.Module, l0 int32) int32

//go:linkname F__Z12ddl_log_syncv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12ddl_log_syncv
func F__Z12ddl_log_syncv(m *base.Module)

//go:linkname F__ZL29ddl_log_execute_entry_no_lockP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL29ddl_log_execute_entry_no_lockP3THDj
func F__ZL29ddl_log_execute_entry_no_lockP3THDj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18read_ddl_log_entryjP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL18read_ddl_log_entryjP16st_ddl_log_entry
func F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16ddl_log_completeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ddl_log_completeP16st_ddl_log_state
func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z21ddl_log_disable_entryP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21ddl_log_disable_entryP16st_ddl_log_state
func F__Z21ddl_log_disable_entryP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z18ddl_log_update_xidP16st_ddl_log_statey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18ddl_log_update_xidP16st_ddl_log_statey
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN19Table_triggers_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_listD2Ev
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb
func F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_
func F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE
func F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type
func F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18st_select_lex_unit10exec_innerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18st_select_lex_unit10exec_innerEv
func F__ZN18st_select_lex_unit10exec_innerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit12write_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11select_unit12write_recordEv
func F__ZN11select_unit12write_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit13delete_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11select_unit13delete_recordEv
func F__ZN11select_unit13delete_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit14update_counterEP5Fieldx github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11select_unit14update_counterEP5Fieldx
func F__ZN11select_unit14update_counterEP5Fieldx(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN13st_select_lex17cleanup_all_joinsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex17cleanup_all_joinsEb
func F__ZN13st_select_lex17cleanup_all_joinsEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL32prepare_record_for_error_messageiP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL32prepare_record_for_error_messageiP5TABLE
func F__ZL32prepare_record_for_error_messageiP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12multi_update10do_updatesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12multi_update10do_updatesEv
func F__ZN12multi_update10do_updatesEv(m *base.Module, l0 int32) int32

//go:linkname F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb
func F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Gcalc_function17reserve_op_bufferEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Gcalc_function17reserve_op_bufferEj
func F__ZN14Gcalc_function17reserve_op_bufferEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listD2Ev
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15gcalc_sub_coordPjiPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15gcalc_sub_coordPjiPKjS1_
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16gcalc_mul_coord1PjPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16gcalc_mul_coord1PjPKjS1_
func F__Z16gcalc_mul_coord1PjPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Gcalc_heap14new_point_infoEddj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Gcalc_heap14new_point_infoEddj
func F__ZN10Gcalc_heap14new_point_infoEddj(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32

//go:linkname F__ZN19Gcalc_scan_iterator5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Gcalc_scan_iterator5resetEv
func F__ZN19Gcalc_scan_iterator5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator19add_events_for_nodeEPNS_5pointE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Gcalc_scan_iterator19add_events_for_nodeEPNS_5pointE
func F__ZN19Gcalc_scan_iterator19add_events_for_nodeEPNS_5pointE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Gcalc_scan_iterator11add_eq_nodeEPN10Gcalc_heap4InfoEPNS_5pointE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Gcalc_scan_iterator11add_eq_nodeEPN10Gcalc_heap4InfoEPNS_5pointE
func F__ZN19Gcalc_scan_iterator11add_eq_nodeEPN10Gcalc_heap4InfoEPNS_5pointE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table
func F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b
func F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z14open_table_defP3THDP11TABLE_SHAREj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14open_table_defP3THDP11TABLE_SHAREj
func F__Z14open_table_defP3THDP11TABLE_SHAREj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Virtual_column_info8fix_exprEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Virtual_column_info8fix_exprEP3THD
func F__ZN19Virtual_column_info8fix_exprEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm
func F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5TABLE17vcol_cleanup_exprEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE17vcol_cleanup_exprEP3THD
func F__ZN5TABLE17vcol_cleanup_exprEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE
func F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z16append_unescapedP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16append_unescapedP6StringPKcmb
func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15rename_file_extPKcS0_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15rename_file_extPKcS0_S0_
func F__Z15rename_file_extPKcS0_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z9get_fieldP11st_mem_rootP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9get_fieldP11st_mem_rootP5Field
func F__Z9get_fieldP11st_mem_rootP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb
func F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def
func F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE4initEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE4initEP3THDP10TABLE_LIST
func F__ZN5TABLE4initEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST17view_check_optionEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17view_check_optionEP3THDb
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_
func F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb
func F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5TABLE33mark_columns_per_binlog_row_imageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE33mark_columns_per_binlog_row_imageEv
func F__ZN5TABLE33mark_columns_per_binlog_row_imageEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE30mark_columns_needed_for_updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE30mark_columns_needed_for_updateEv
func F__ZN5TABLE30mark_columns_needed_for_updateEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE30mark_virtual_columns_for_writeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE30mark_virtual_columns_for_writeEb
func F__ZN5TABLE30mark_virtual_columns_for_writeEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE19restore_blob_valuesEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE19restore_blob_valuesEP6Stringb
func F__ZN5TABLE19restore_blob_valuesEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE10alloc_keysEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE10alloc_keysEj
func F__ZN5TABLE10alloc_keysEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b
func F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv
func F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE
func F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8TR_table6updateEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8TR_table6updateEyy
func F__ZN8TR_table6updateEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F__ZN5TABLE18key_storage_lengthEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE18key_storage_lengthEj
func F__ZN5TABLE18key_storage_lengthEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_
func F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm
func F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z16set_current_dateP3THDP13st_mysql_time github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16set_current_dateP3THDP13st_mysql_time
func F__Z16set_current_dateP3THDP13st_mysql_time(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj
func F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6Unique5mergeEP5TABLEPhmb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN6Unique5mergeEP5TABLEPhmb
func F__ZN6Unique5mergeEP5TABLEPhmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_XXH3_len_129to240_64b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_XXH3_len_129to240_64b
func F_XXH3_len_129to240_64b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F_XXH3_64bits_withSeed github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_XXH3_64bits_withSeed
func F_XXH3_64bits_withSeed(m *base.Module, l0 int32, l1 int32, l2 int64) int64

//go:linkname F__ZN14partition_info16init_column_partEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info16init_column_partEP3THD
func F__ZN14partition_info16init_column_partEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Alter_infoC2ERKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Alter_infoC2ERKS_P11st_mem_root
func F__ZN10Alter_infoC2ERKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24default_regex_flags_pcreP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24default_regex_flags_pcreP3THD
func F__Z24default_regex_flags_pcreP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t
func F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb
func F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12mhnsw_insertP5TABLEP6st_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12mhnsw_insertP5TABLEP6st_key
func F__Z12mhnsw_insertP5TABLEP6st_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb
func F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev
func F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15mhnsw_read_nextP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15mhnsw_read_nextP5TABLE
func F__Z15mhnsw_read_nextP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z12ut_print_bufP8_IO_FILEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12ut_print_bufP8_IO_FILEPKvm
func F__Z12ut_print_bufP8_IO_FILEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11ut_get_namePK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11ut_get_namePK5trx_tPKc
func F__Z11ut_get_namePK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9ut_strerr7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9ut_strerr7dberr_t
func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsE7dberr_t
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib4infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN2ib4infoD2Ev
func F__ZN2ib4infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib5errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib5errorD2Ev
func F__ZN2ib5errorD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib5fatalD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib5fatalD2Ev
func F__ZN2ib5fatalD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib13error_or_warnD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib13error_or_warnD2Ev
func F__ZN2ib13error_or_warnD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib14fatal_or_errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib14fatal_or_errorD2Ev
func F__ZN2ib14fatal_or_errorD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tpool_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_tpool_wait_begin
func F_tpool_wait_begin(m *base.Module)

//go:linkname F_tpool_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_tpool_wait_end
func F_tpool_wait_end(m *base.Module)

//go:linkname F__ZN5tpool10task_groupD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool10task_groupD2Ev
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool13waitable_task4waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5tpool13waitable_task4waitEv
func F__ZN5tpool13waitable_task4waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool19thread_pool_generic10add_threadEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool19thread_pool_generic10add_threadEv
func F__ZN5tpool19thread_pool_generic10add_threadEv(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv
func F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv(m *base.Module, l0 int32)

//go:linkname F__Z16ib_vector_createP10ib_alloc_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ib_vector_createP10ib_alloc_tmm
func F__Z16ib_vector_createP10ib_alloc_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16ib_vector_resizeP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16ib_vector_resizeP11ib_vector_t
func F__Z16ib_vector_resizeP11ib_vector_t(m *base.Module, l0 int32)

//go:linkname F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv
func F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN14srw_mutex_implILb1EE4wakeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14srw_mutex_implILb1EE4wakeEv
func F__ZN14srw_mutex_implILb1EE4wakeEv(m *base.Module, l0 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE4wakeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14ssux_lock_implILb1EE4wakeEv
func F__ZN14ssux_lock_implILb1EE4wakeEv(m *base.Module, l0 int32)

//go:linkname F__ZN14srw_mutex_implILb1EE13wait_and_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14srw_mutex_implILb1EE13wait_and_lockEv
func F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m *base.Module, l0 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE7wr_waitEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14ssux_lock_implILb1EE7wr_waitEj
func F__ZN14ssux_lock_implILb1EE7wr_waitEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv
func F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7rd_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9srw_lock_ILb1EE7rd_waitEv
func F__ZN9srw_lock_ILb1EE7rd_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9srw_lock_ILb1EE7wr_waitEv
func F__ZN9srw_lock_ILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile21read_first_page_flagsEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Datafile21read_first_page_flagsEPKh
func F__ZN8Datafile21read_first_page_flagsEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14read_link_filePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14read_link_filePKc
func F__ZL14read_link_filePKc(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Tablespace8shutdownEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Tablespace8shutdownEv
func F__ZN10Tablespace8shutdownEv(m *base.Module, l0 int32)

//go:linkname F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t
func F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb
func F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z20sym_tab_free_privateP9sym_tab_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20sym_tab_free_privateP9sym_tab_t
func F__Z20sym_tab_free_privateP9sym_tab_t(m *base.Module, l0 int32)

//go:linkname F__Z18sym_tab_rebind_litP10sym_node_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18sym_tab_rebind_litP10sym_node_tPKvm
func F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb
func F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21buf_read_ahead_linear9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21buf_read_ahead_linear9page_id_t
func F__Z21buf_read_ahead_linear9page_id_t(m *base.Module, l0 int64)

//go:linkname F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm
func F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t
func F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ZN5mtr_t7encryptEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7encryptEv
func F__ZN5mtr_t7encryptEv(m *base.Module, l0 int32) int32

//go:linkname F_posix_fadvise github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_posix_fadvise
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__Z16fts_get_table_idPK11fts_table_tPc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16fts_get_table_idPK11fts_table_tPc
func F__Z16fts_get_table_idPK11fts_table_tPc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z19dict_stats_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19dict_stats_shutdownv
func F__Z19dict_stats_shutdownv(m *base.Module)

//go:linkname F__Z17fil_page_compressPKhPhjmb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17fil_page_compressPKhPhjmb
func F__Z17fil_page_compressPKhPhjmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t
func F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t
func F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t
func F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20row_update_for_mysqlP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20row_update_for_mysqlP14row_prebuilt_t
func F__Z20row_update_for_mysqlP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk
func F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL14mem_heap_emptyP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14mem_heap_emptyP16mem_block_info_t
func F__ZL14mem_heap_emptyP16mem_block_info_t(m *base.Module, l0 int32)

//go:linkname F__Z22row_search_max_autoincP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22row_search_max_autoincP12dict_index_t
func F__Z22row_search_max_autoincP12dict_index_t(m *base.Module, l0 int32) int64

//go:linkname F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE
func F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc
func F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18fts_optimize_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18fts_optimize_tableP12dict_table_t
func F__Z18fts_optimize_tableP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st
func F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13fts_word_freeP10fts_word_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13fts_word_freeP10fts_word_t
func F__Z13fts_word_freeP10fts_word_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_optimize_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21fts_optimize_shutdownv
func F__Z21fts_optimize_shutdownv(m *base.Module)

//go:linkname F__Z14fts_cache_initP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_cache_initP11fts_cache_t
func F__Z14fts_cache_initP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_index_get_charsetP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21fts_index_get_charsetP12dict_index_t
func F__Z21fts_index_get_charsetP12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__Z15fts_cache_clearP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fts_cache_clearP11fts_cache_t
func F__Z15fts_cache_clearP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL17fts_cache_destroyP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17fts_cache_destroyP11fts_cache_t
func F__ZL17fts_cache_destroyP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t
func F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb
func F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14fts_sync_tableP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14fts_sync_tableP12dict_table_tb
func F__Z14fts_sync_tableP12dict_table_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t
func F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_
func F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16row_merge_bulk_tC2EP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16row_merge_bulk_tC2EP12dict_table_tb
func F__ZN16row_merge_bulk_tC2EP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t
func F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21btr_node_ptr_max_sizePK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21btr_node_ptr_max_sizePK12dict_index_t
func F__ZL21btr_node_ptr_max_sizePK12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t
func F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN5mtr_t18index_lock_upgradeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t18index_lock_upgradeEv
func F__ZN5mtr_t18index_lock_upgradeEv(m *base.Module, l0 int32)

//go:linkname F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t
func F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb
func F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t
func F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t
func F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t
func F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t
func F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z16pars_like_rebindP10sym_node_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16pars_like_rebindP10sym_node_tPKhm
func F__Z16pars_like_rebindP10sym_node_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8pars_sqlP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z8pars_sqlP11pars_info_tPKc
func F__Z8pars_sqlP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm
func F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj
func F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy
func F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm
func F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t
func F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15dict_stats_saveP12dict_table_tjy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15dict_stats_saveP12dict_table_tjy
func F__ZL15dict_stats_saveP12dict_table_tjy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23innobase_table_is_emptyP14row_prebuilt_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23innobase_table_is_emptyP14row_prebuilt_tb
func F__ZL23innobase_table_is_emptyP14row_prebuilt_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b
func F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t
func F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL24commit_unlock_and_unlinkP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24commit_unlock_and_unlinkP5trx_t
func F__ZL24commit_unlock_and_unlinkP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_index_t19clear_instant_alterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_index_t19clear_instant_alterEv
func F__ZN12dict_index_t19clear_instant_alterEv(m *base.Module, l0 int32)

//go:linkname F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm
func F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL20cmp_dtuple_rec_bytesPKhRK12dict_index_tRK8dtuple_tPim github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20cmp_dtuple_rec_bytesPKhRK12dict_index_tRK8dtuple_tPim
func F__ZL20cmp_dtuple_rec_bytesPKhRK12dict_index_tRK8dtuple_tPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm
func F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t
func F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt
func F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t
func F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z15que_fork_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15que_fork_createP16mem_block_info_t
func F__Z15que_fork_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t
func F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z15que_run_threadsP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15que_run_threadsP9que_thr_t
func F__Z15que_run_threadsP9que_thr_t(m *base.Module, l0 int32)

//go:linkname F__ZN11purge_sys_t17undo_truncate_tryEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11purge_sys_t17undo_truncate_tryEjj
func F__ZN11purge_sys_t17undo_truncate_tryEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26trx_purge_truncate_historyv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26trx_purge_truncate_historyv
func F__Z26trx_purge_truncate_historyv(m *base.Module)

//go:linkname F__Z9trx_purgeP5trx_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z9trx_purgeP5trx_tmm
func F__Z9trx_purgeP5trx_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t
func F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10trx_rseg_t7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10trx_rseg_t7destroyEv
func F__ZN10trx_rseg_t7destroyEv(m *base.Module, l0 int32)

//go:linkname F__ZN10trx_rseg_t4initEP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10trx_rseg_t4initEP11fil_space_tj
func F__ZN10trx_rseg_t4initEP11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z29trx_rseg_update_binlog_offsetP11buf_block_tPKcyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z29trx_rseg_update_binlog_offsetP11buf_block_tPKcyP5mtr_t
func F__Z29trx_rseg_update_binlog_offsetP11buf_block_tPKcyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__ZN9trx_sys_t12history_sizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9trx_sys_t12history_sizeEv
func F__ZN9trx_sys_t12history_sizeEv(m *base.Module) int32

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN8DeadlockL6reportEP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8DeadlockL6reportEP5trx_tb
func F__ZN8DeadlockL6reportEP5trx_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t
func F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10lock_sys_t14deadlock_checkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10lock_sys_t14deadlock_checkEv
func F__ZN10lock_sys_t14deadlock_checkEv(m *base.Module)

//go:linkname F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t
func F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z18lock_update_insertPK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18lock_update_insertPK11buf_block_tPKh
func F__Z18lock_update_insertPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18lock_update_deletePK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18lock_update_deletePK11buf_block_tPKh
func F__Z18lock_update_deletePK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t
func F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm
func F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__210__stdinbufIcE9__getcharEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__210__stdinbufIcE9__getcharEb
func F__ZNSt3__210__stdinbufIcE9__getcharEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__210__stdinbufIwE9__getcharEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__210__stdinbufIwE9__getcharEb
func F__ZNSt3__210__stdinbufIwE9__getcharEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9btr_cur_t18search_info_updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9btr_cur_t18search_info_updateEv
func F__ZNK9btr_cur_t18search_info_updateEv(m *base.Module, l0 int32)

//go:linkname F__Z32btr_search_update_hash_on_deleteP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_search_update_hash_on_deleteP9btr_cur_t
func F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m *base.Module, l0 int32)

//go:linkname F__Z32btr_search_update_hash_on_insertP9btr_cur_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32btr_search_update_hash_on_insertP9btr_cur_tb
func F__Z32btr_search_update_hash_on_insertP9btr_cur_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15btr_read_failed7dberr_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15btr_read_failed7dberr_tRK12dict_index_t
func F__Z15btr_read_failed7dberr_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t
func F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb
func F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK11buf_dblwr_t10print_infoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11buf_dblwr_t10print_infoEv
func F__ZNK11buf_dblwr_t10print_infoEv(m *base.Module)

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17fil_space_encryptPK11fil_space_tmPhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17fil_space_encryptPK11fil_space_tmPhS2_
func F__Z17fil_space_encryptPK11fil_space_tmPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24fil_crypt_set_thread_cntj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24fil_crypt_set_thread_cntj
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo11create_pageEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11create_pageEyj
func F__ZN20fsp_binlog_page_fifo11create_pageEyj(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t
func F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh
func F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z16crc32_pread_pageiPhjm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16crc32_pread_pageiPhjm
func F__Z16crc32_pread_pageiPhjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj
func F__Z20fsp_log_binlog_writeP5mtr_tP21fsp_binlog_page_entryyjjj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z27fsp_binlog_tablespace_closey github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27fsp_binlog_tablespace_closey
func F__Z27fsp_binlog_tablespace_closey(m *base.Module, l0 int64)

//go:linkname F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS
func F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm
func F__ZL20serialize_gtid_stateP21rpl_binlog_state_basePhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17alloc_oob_contextj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17alloc_oob_contextj
func F__ZL17alloc_oob_contextj(m *base.Module) int32

//go:linkname F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t
func F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18binlog_recover_endy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18binlog_recover_endy
func F__Z18binlog_recover_endy(m *base.Module)

//go:linkname F__ZL18mlog_decode_varintPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18mlog_decode_varintPKh
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t4trimE9page_id_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t4trimE9page_id_ty
func F__ZN10recv_sys_t4trimE9page_id_ty(m *base.Module, l0 int64, l1 int64)

//go:linkname F__ZN10recv_sys_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t5clearEv
func F__ZN10recv_sys_t5clearEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t6rewindEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t6rewindEPKhS1_
func F__ZN10recv_sys_t6rewindEPKhS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb
func F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm
func F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__ZN10recv_sys_t9parse_oomEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t9parse_oomEv
func F__ZN10recv_sys_t9parse_oomEv(m *base.Module)

//go:linkname F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm
func F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL11log_unknownv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL11log_unknownv
func F__ZL11log_unknownv(m *base.Module) int32

//go:linkname F__ZL23store_freed_or_init_rec9page_id_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23store_freed_or_init_rec9page_id_tb
func F__ZL23store_freed_or_init_rec9page_id_tb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZL18log_decrypt_legacyPhPKhS1_jS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18log_decrypt_legacyPhPKhS1_jS_
func F__ZL18log_decrypt_legacyPhPKhS1_jS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL14log_parse_file9page_id_tbhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14log_parse_file9page_id_tbhPKhj
func F__ZL14log_parse_file9page_id_tbhPKhj(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20log_record_corruptedv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20log_record_corruptedv
func F__ZL20log_record_corruptedv(m *base.Module) int32

//go:linkname F__ZL21log_page_id_corruptedv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21log_page_id_corruptedv
func F__ZL21log_page_id_corruptedv(m *base.Module) int32

//go:linkname F__ZL15log_page_modifyjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15log_page_modifyjj
func F__ZL15log_page_modifyjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10recv_sys_t5applyEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t5applyEb
func F__ZN10recv_sys_t5applyEb(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t14set_corrupt_fsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t14set_corrupt_fsEv
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module)

//go:linkname F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh
func F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11fil_space_t16prepare_acquiredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11fil_space_t16prepare_acquiredEv
func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL18fil_node_open_fileP10fil_node_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18fil_node_open_fileP10fil_node_tPKhb
func F__ZL18fil_node_open_fileP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11fil_space_t19acquire_and_prepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t19acquire_and_prepareEv
func F__ZN11fil_space_t19acquire_and_prepareEv(m *base.Module, l0 int32) int32

//go:linkname F__Z23fil_assign_new_space_idPj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23fil_assign_new_space_idPj
func F__Z23fil_assign_new_space_idPj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_
func F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_close_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20fil_close_tablespacej
func F__Z20fil_close_tablespacej(m *base.Module, l0 int32)

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z32os_file_create_subdirs_if_neededPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z32os_file_create_subdirs_if_neededPKc
func F__Z32os_file_create_subdirs_if_neededPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z14os_file_statusPKcPbP14os_file_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14os_file_statusPKcPbP14os_file_type_t
func F__Z14os_file_statusPKcPbP14os_file_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30os_file_handle_error_cond_exitPKcS0_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30os_file_handle_error_cond_exitPKcS0_bb
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19os_file_rename_funcPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19os_file_rename_funcPKcS0_
func F__Z19os_file_rename_funcPKcS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_get_sizei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_get_sizei
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64

//go:linkname F__Z15os_file_set_eofP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15os_file_set_eofP8_IO_FILE
func F__Z15os_file_set_eofP8_IO_FILE(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_set_sizePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16os_file_set_sizePKciyb
func F__Z16os_file_set_sizePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__Z21os_aio_pending_writesv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21os_aio_pending_writesv
func F__Z21os_aio_pending_writesv(m *base.Module) int32

//go:linkname F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv
func F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10buf_pool_t19page_cleaner_wakeupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t19page_cleaner_wakeupEb
func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z29buf_flush_update_zip_checksumPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29buf_flush_update_zip_checksumPhm
func F__Z29buf_flush_update_zip_checksumPhm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb
func F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z14buf_flush_waityb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14buf_flush_waityb
func F__Z14buf_flush_waityb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__Z15buf_flush_aheadyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15buf_flush_aheadyb
func F__Z15buf_flush_aheadyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZNK10buf_pool_t16print_flush_infoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10buf_pool_t16print_flush_infoEv
func F__ZNK10buf_pool_t16print_flush_infoEv(m *base.Module)

//go:linkname F__Z19log_make_checkpointv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19log_make_checkpointv
func F__Z19log_make_checkpointv(m *base.Module)

//go:linkname F__ZNK15mtr_memo_slot_t7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK15mtr_memo_slot_t7releaseEv
func F__ZNK15mtr_memo_slot_t7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t19process_freed_pagesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t19process_freed_pagesEv
func F__ZN5mtr_t19process_freed_pagesEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t18commit_log_releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t18commit_log_releaseEv
func F__ZN5mtr_t18commit_log_releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t8do_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5mtr_t8do_writeEv
func F__ZN5mtr_t8do_writeEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6crc32cEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t6crc32cEv
func F__ZN5mtr_t6crc32cEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12commit_filesEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t12commit_filesEy
func F__ZN5mtr_t12commit_filesEy(m *base.Module, l0 int32, l1 int64) int64

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9page_lockEP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t9page_lockEP11buf_block_tm
func F__ZN5mtr_t9page_lockEP11buf_block_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z16page_set_autoincP11buf_block_tyP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16page_set_autoincP11buf_block_tyP5mtr_tb
func F__Z16page_set_autoincP11buf_block_tyP5mtr_tb(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t
func F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32)

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19dict_load_table_oneR5mtr_tRKN3st_4spanIKcEE17dict_err_ignore_tRNSt3__25dequeIPS3_12ut_allocatorISA_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL19dict_load_table_oneR5mtr_tRKN3st_4spanIKcEE17dict_err_ignore_tRNSt3__25dequeIPS3_12ut_allocatorISA_Lb1EEEE
func F__ZL19dict_load_table_oneR5mtr_tRKN3st_4spanIKcEE17dict_err_ignore_tRNSt3__25dequeIPS3_12ut_allocatorISA_Lb1EEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6logger5writeEPKcl github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6logger5writeEPKcl
func F__ZN2ib6logger5writeEPKcl(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t
func F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE
func F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m *base.Module, l0 int32) int32

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t
func F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket
func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12row_log_freeP9row_log_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12row_log_freeP9row_log_t
func F__Z12row_log_freeP9row_log_t(m *base.Module, l0 int32)

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt
func F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t7memmoveERK11buf_block_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7memmoveERK11buf_block_tmmm
func F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t
func F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t
func F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F__ZN15page_hash_latch14read_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15page_hash_latch14read_lock_waitEv
func F__ZN15page_hash_latch14read_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t8withdrawER10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8withdrawER10buf_page_t
func F__ZN10buf_pool_t8withdrawER10buf_page_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10buf_pool_t8io_buf_t7reserveEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t8io_buf_t7reserveEb
func F__ZN10buf_pool_t8io_buf_t7reserveEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN9range_set9add_rangeE7range_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9range_set9add_rangeE7range_t
func F__ZN9range_set9add_rangeE7range_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18buf_zip_decompressP11buf_block_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18buf_zip_decompressP11buf_block_tb
func F__Z18buf_zip_decompressP11buf_block_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv(m *base.Module, l0 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj
func F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20buf_LRU_remove_blockP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20buf_LRU_remove_blockP10buf_page_t
func F__ZL20buf_LRU_remove_blockP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m *base.Module, l0 int32)

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z38trx_i_s_possibly_fetch_data_into_cachev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38trx_i_s_possibly_fetch_data_into_cachev
func F__Z38trx_i_s_possibly_fetch_data_into_cachev(m *base.Module) int32

//go:linkname F__Z24trx_i_s_cache_start_readv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24trx_i_s_cache_start_readv
func F__Z24trx_i_s_cache_start_readv(m *base.Module)

//go:linkname F__Z22trx_i_s_cache_end_readv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22trx_i_s_cache_end_readv
func F__Z22trx_i_s_cache_end_readv(m *base.Module)

//go:linkname F__Z27trx_i_s_cache_get_rows_used9i_s_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27trx_i_s_cache_get_rows_used9i_s_table
func F__Z27trx_i_s_cache_get_rows_used9i_s_table(m *base.Module, l0 int32) int32

//go:linkname F__Z25trx_i_s_cache_get_nth_row9i_s_tablem github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25trx_i_s_cache_get_nth_row9i_s_tablem
func F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm
func F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_
func F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL11acquire_thdPPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL11acquire_thdPPv
func F__ZL11acquire_thdPPv(m *base.Module, l0 int32) int32

//go:linkname F__ZL11release_thdP5trx_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL11release_thdP5trx_tPv
func F__ZL11release_thdP5trx_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11purge_sys_t18wake_if_not_activeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11purge_sys_t18wake_if_not_activeEv
func F__ZN11purge_sys_t18wake_if_not_activeEv(m *base.Module)

//go:linkname F__Z18srv_purge_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18srv_purge_shutdownv
func F__Z18srv_purge_shutdownv(m *base.Module)

//go:linkname F__ZN17group_commit_lock11set_pendingEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17group_commit_lock11set_pendingEy
func F__ZN17group_commit_lock11set_pendingEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN10log_file_t5writeEyN3st_4spanIKhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10log_file_t5writeEyN3st_4spanIKhEE
func F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z18log_resize_releasev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18log_resize_releasev
func F__Z18log_resize_releasev(m *base.Module)

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z27log_write_and_flush_preparev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27log_write_and_flush_preparev
func F__Z27log_write_and_flush_preparev(m *base.Module)

//go:linkname F__Z19log_write_and_flushv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19log_write_and_flushv
func F__Z19log_write_and_flushv(m *base.Module)

//go:linkname F__ZN5log_t13resize_renameEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5log_t13resize_renameEv
func F__ZN5log_t13resize_renameEv(m *base.Module) int32

//go:linkname F__Z25srv_undo_tablespaces_initbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25srv_undo_tablespaces_initbP5mtr_t
func F__Z25srv_undo_tablespaces_initbP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_
func F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t
func F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t4findEP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t4findEP5trx_tyb
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN9trx_sys_t11register_rwEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9trx_sys_t11register_rwEP5trx_t
func F__ZN9trx_sys_t11register_rwEP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9mtr_buf_t4pushEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9mtr_buf_t4pushEPKhj
func F__ZN9mtr_buf_t4pushEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZL13trx_start_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13trx_start_lowP5trx_tb
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z31trx_start_if_not_started_xa_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31trx_start_if_not_started_xa_lowP5trx_tb
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28trx_start_if_not_started_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28trx_start_if_not_started_lowP5trx_tb
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22trx_start_internal_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22trx_start_internal_lowP5trx_tb
func F__Z22trx_start_internal_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14yy_fatal_errorPKcPv_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14yy_fatal_errorPKcPv_2
func F__ZL14yy_fatal_errorPKcPv_2(m *base.Module, l0 int32)

//go:linkname F__Z30innobase_create_background_thdPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30innobase_create_background_thdPKc
func F__Z30innobase_create_background_thdPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z21thd_lock_wait_timeoutP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21thd_lock_wait_timeoutP3THD
func F__Z21thd_lock_wait_timeoutP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_trx_allocateP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21innobase_trx_allocateP3THD
func F__Z21innobase_trx_allocateP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20normalize_table_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20normalize_table_namePcmPKc
func F__Z20normalize_table_namePcmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11ib_senderrfP3THD14ib_log_level_tjz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11ib_senderrfP3THD14ib_log_level_tjz
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17innobase_strnxfrmPK15charset_info_stPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17innobase_strnxfrmPK15charset_info_stPKhm
func F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t
func F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function
func F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11ha_innobase21is_innodb_strict_modeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11ha_innobase21is_innodb_strict_modeEP3THD
func F__ZN11ha_innobase21is_innodb_strict_modeEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m
func F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7ib_errfP3THD14ib_log_level_tjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z7ib_errfP3THD14ib_log_level_tjPKcz
func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN7ha_tina16find_current_rowEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7ha_tina16find_current_rowEPh
func F__ZN7ha_tina16find_current_rowEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7ha_tina16init_tina_writerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7ha_tina16init_tina_writerEv
func F__ZN7ha_tina16init_tina_writerEv(m *base.Module, l0 int32) int32

//go:linkname F_hp_get_new_block github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_hp_get_new_block
func F_hp_get_new_block(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_hp_rec_hashnr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_hp_rec_hashnr
func F_hp_rec_hashnr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_hp_rec_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_hp_rec_key_cmp
func F_hp_rec_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_myrg_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_myrg_rkey
func F_myrg_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm
func F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK17Field_assoc_array14element_by_keyEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK17Field_assoc_array14element_by_keyEP3THDP6String
func F__ZNK17Field_assoc_array14element_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_method_funcI17Item_handled_funcE14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Item_method_funcI17Item_handled_funcE14append_for_logEP3THDP6String
func F__ZN16Item_method_funcI17Item_handled_funcE14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL5inet6v github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL5inet6v
func F__ZL5inet6v(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i
func F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none
func F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11MDL_context16try_acquire_lockEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context16try_acquire_lockEP11MDL_request
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context13find_deadlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context13find_deadlockEv
func F__ZN11MDL_context13find_deadlockEv(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd
func F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context27release_transactional_locksEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context27release_transactional_locksEP3THD
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_context23release_statement_locksEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MDL_context23release_statement_locksEv
func F__ZN11MDL_context23release_statement_locksEv(m *base.Module, l0 int32)

//go:linkname F__Z21trans_commit_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21trans_commit_implicitP3THD
func F__Z21trans_commit_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14trans_rollbackP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14trans_rollbackP3THD
func F__Z14trans_rollbackP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z23trans_rollback_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23trans_rollback_implicitP3THD
func F__Z23trans_rollback_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy
func F__ZN7handler15calculate_costsEP13Cost_estimatejjjjyyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64)

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb
func F__ZL19make_cond_for_indexP3THDP4ItemP5TABLEjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb
func F__ZL19make_cond_remainderP3THDP4ItemP5TABLEjbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z45fix_semijoin_strategies_for_picked_join_orderP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z45fix_semijoin_strategies_for_picked_join_orderP4JOIN
func F__Z45fix_semijoin_strategies_for_picked_join_orderP4JOIN(m *base.Module, l0 int32)

//go:linkname F__ZL15remove_sj_condsP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15remove_sj_condsP3THDPP4Item
func F__ZL15remove_sj_condsP3THDPP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29remove_subq_pushed_predicatesP4JOINPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL29remove_subq_pushed_predicatesP4JOINPP4Item
func F__ZL29remove_subq_pushed_predicatesP4JOINPP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4JOIN31optimize_unflattened_subqueriesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN31optimize_unflattened_subqueriesEv
func F__ZN4JOIN31optimize_unflattened_subqueriesEv(m *base.Module, l0 int32) int32

//go:linkname F__Z29cleanup_empty_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29cleanup_empty_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTE
func F__Z29cleanup_empty_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root
func F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param
func F__ZNK5Field33rpl_conv_type_from_same_data_typeEtPK14Relay_log_infoRK10Conv_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Apc_target20process_apc_requestsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Apc_target20process_apc_requestsEb
func F__ZN10Apc_target20process_apc_requestsEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer12start_objectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Json_writer12start_objectEv
func F__ZN11Json_writer12start_objectEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer11start_arrayEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer11start_arrayEv
func F__ZN11Json_writer11start_arrayEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer10end_objectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10end_objectEv
func F__ZN11Json_writer10end_objectEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer9end_arrayEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer9end_arrayEv
func F__ZN11Json_writer9end_arrayEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer10add_memberEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer10add_memberEPKc
func F__ZN11Json_writer10add_memberEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Json_writer7add_ullEy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer7add_ullEy
func F__ZN11Json_writer7add_ullEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer7add_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer7add_strEPKcm
func F__ZN11Json_writer7add_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Json_writer10add_doubleEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10add_doubleEd
func F__ZN11Json_writer10add_doubleEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN11Json_writer8add_boolEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer8add_boolEb
func F__ZN11Json_writer8add_boolEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer7add_strEPKc
func F__ZN11Json_writer7add_strEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21rpl_binlog_state_base12reset_nolockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21rpl_binlog_state_base12reset_nolockEv
func F__ZN21rpl_binlog_state_base12reset_nolockEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid
func F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL11push_stringP3THDP4ListI4ItemEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL11push_stringP3THDP4ListI4ItemEP6String
func F__ZL11push_stringP3THDP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20Explain_quick_select21print_extra_recursiveEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Explain_quick_select21print_extra_recursiveEP6String
func F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z24my_timestamp_from_binaryP10my_timevalPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24my_timestamp_from_binaryP10my_timevalPKhj
func F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string
func F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN25Lex_extended_collation_st11set_by_nameEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN25Lex_extended_collation_st11set_by_nameEPKcm
func F__ZN25Lex_extended_collation_st11set_by_nameEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv
func F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler26is_traditional_scalar_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler26is_traditional_scalar_typeEv
func F__ZNK12Type_handler26is_traditional_scalar_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string
func F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Float9to_stringEP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Float9to_stringEP6Stringj
func F__ZNK5Float9to_stringEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime7to_TIMEEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK26Timestamp_or_zero_datetime7to_TIMEEP3THDP13st_mysql_time11date_mode_t
func F__ZNK26Timestamp_or_zero_datetime7to_TIMEEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj
func F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm
func F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8DatetimeC2EP3THDRK10my_timeval github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8DatetimeC2EP3THDRK10my_timeval
func F__ZN8DatetimeC2EP3THDRK10my_timeval(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj
func F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12Type_handler33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition
func F__ZNK12Type_handler33sp_variable_declarations_finalizeEP3THDP3LEXiRK17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK26Type_handler_string_result32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK26Type_handler_string_result32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes
func F__ZNK26Type_handler_string_result32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native
func F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2
func F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4DateC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4DateC2EP3THDP4Item
func F__ZN4DateC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8DatetimeC2EP3THDP4Item
func F__ZN8DatetimeC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_
func F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej
func F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_stringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_stringD2Ev
func F__ZN13Binary_stringD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD
func F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list
func F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10StringPack4packEPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10StringPack4packEPhPKh
func F__ZNK10StringPack4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Type_handler_json_common15type_collectionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN24Type_handler_json_common15type_collectionEv
func F__ZN24Type_handler_json_common15type_collectionEv(m *base.Module) int32

//go:linkname F__ZN12Field_vector18report_wrong_valueERK7ErrConv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Field_vector18report_wrong_valueERK7ErrConv
func F__ZN12Field_vector18report_wrong_valueERK7ErrConv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8tc_purgev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z8tc_purgev
func F__Z8tc_purgev(m *base.Module)

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__Z11tdc_iterateP3THDPFcPvS1_ES1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11tdc_iterateP3THDPFcPvS1_ES1_b
func F__Z11tdc_iterateP3THDPFcPvS1_ES1_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15tc_remove_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15tc_remove_tableP5TABLE
func F__ZL15tc_remove_tableP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZN20Table_cache_instance25lock_and_check_contentionEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN20Table_cache_instance25lock_and_check_contentionEjj
func F__ZN20Table_cache_instance25lock_and_check_contentionEjj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16tc_release_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16tc_release_tableP5TABLE
func F__Z16tc_release_tableP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z9tdc_purgeb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9tdc_purgeb
func F__Z9tdc_purgeb(m *base.Module, l0 int32)

//go:linkname F__ZL26tdc_delete_share_from_hashP11TDC_element github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL26tdc_delete_share_from_hashP11TDC_element
func F__ZL26tdc_delete_share_from_hashP11TDC_element(m *base.Module, l0 int32)

//go:linkname F__Z14tdc_lock_shareP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14tdc_lock_shareP3THDPKcS2_
func F__Z14tdc_lock_shareP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11TDC_element12flush_unusedEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11TDC_element12flush_unusedEb
func F__ZN11TDC_element12flush_unusedEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11TDC_element5flushEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TDC_element5flushEP3THDb
func F__ZN11TDC_element5flushEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL19compare_order_listsP10SQL_I_ListI8st_orderEiS2_i github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19compare_order_listsP10SQL_I_ListI8st_orderEiS2_i
func F__ZL19compare_order_listsP10SQL_I_ListI8st_orderEiS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Partition_read_cursor4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN21Partition_read_cursor4nextEv
func F__ZN21Partition_read_cursor4nextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Table_read_cursor5fetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Table_read_cursor5fetchEv
func F__ZN17Table_read_cursor5fetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv
func F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv(m *base.Module, l0 int32)

//go:linkname F__ZN23Frame_positional_cursor21save_positional_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23Frame_positional_cursor21save_positional_valueEv
func F__ZN23Frame_positional_cursor21save_positional_valueEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv
func F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv(m *base.Module, l0 int32)

//go:linkname F__ZN11With_clause18check_dependenciesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11With_clause18check_dependenciesEv
func F__ZN11With_clause18check_dependenciesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy
func F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3LEX36prepare_unreferenced_in_with_clausesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX36prepare_unreferenced_in_with_clausesEv
func F__ZN3LEX36prepare_unreferenced_in_with_clausesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11With_clause5printEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11With_clause5printEP3THDP6String15enum_query_type
func F__ZN11With_clause5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19sequence_definition16check_and_adjustEP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19sequence_definition16check_and_adjustEP3THDbb
func F__ZN19sequence_definition16check_and_adjustEP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE
func F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD20open_temporary_tableEP10TABLE_LIST
func F__ZN3THD20open_temporary_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26backup_set_alter_copy_lockP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26backup_set_alter_copy_lockP3THDP5TABLE
func F__Z26backup_set_alter_copy_lockP3THDP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z28backup_reset_alter_copy_lockP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28backup_reset_alter_copy_lockP3THD
func F__Z28backup_reset_alter_copy_lockP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14backup_log_ddlPK15backup_log_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14backup_log_ddlPK15backup_log_info
func F__Z14backup_log_ddlPK15backup_log_info(m *base.Module, l0 int32)

//go:linkname F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head
func F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer14add_table_nameEPK5TABLE
func F__ZN11Json_writer14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15trace_conditionP3THDPKcS2_P4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15trace_conditionP3THDPKcS2_P4ItemS2_
func F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z22print_final_join_orderP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22print_final_join_orderP4JOIN
func F__Z22print_final_join_orderP4JOIN(m *base.Module, l0 int32)

//go:linkname F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi
func F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20position_in_intervalP5FieldPKhjRKNSt3__212basic_stringIcNS3_11char_traitsIcEENS3_9allocatorIcEEEESB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL20position_in_intervalP5FieldPKhjRKNSt3__212basic_stringIcNS3_11char_traitsIcEENS3_9allocatorIcEEEESB_
func F__ZL20position_in_intervalP5FieldPKhjRKNSt3__212basic_stringIcNS3_11char_traitsIcEENS3_9allocatorIcEEEESB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64

//go:linkname F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm
func F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st
func F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Optimizer_hint_parser25Table_name_list_container3addEPS_ONS_10Table_nameE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Optimizer_hint_parser25Table_name_list_container3addEPS_ONS_10Table_nameE
func F__ZN21Optimizer_hint_parser25Table_name_list_container3addEPS_ONS_10Table_nameE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name
func F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path9from_textERK16system_variablesP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path9from_textERK16system_variablesP6String
func F__ZN8Sql_path9from_textERK16system_variablesP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32
