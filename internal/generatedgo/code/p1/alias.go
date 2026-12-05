package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	_ "unsafe"
)

//go:linkname F___wasm_call_ctors github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasm_call_ctors
func F___wasm_call_ctors(m *base.Module)

//go:linkname F_strlen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strlen
func F_strlen(m *base.Module, l0 int32) int32

//go:linkname F___wasi_clock_time_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_clock_time_get
func F___wasi_clock_time_get(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___wasi_fd_fdstat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_fd_fdstat_get
func F___wasi_fd_fdstat_get(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_fd_read github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_read
func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_path_filestat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_path_filestat_get
func F___wasi_path_filestat_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_poll_oneoff github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_poll_oneoff
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

//go:linkname F___wasi_thread_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_thread_exit
func F___wasi_thread_exit(m *base.Module)

//go:linkname F___wasilibc_futex_wait_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wasilibc_futex_wait_wasix
func F___wasilibc_futex_wait_wasix(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F___wasilibc_futex_wake_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasilibc_futex_wake_wasix
func F___wasilibc_futex_wake_wasix(m *base.Module, l0 int32, l1 int32)

//go:linkname F___pthread_setcancelstate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_setcancelstate
func F___pthread_setcancelstate(m *base.Module, l0 int32, l1 int32)

//go:linkname F___timedwait_cp github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___timedwait_cp
func F___timedwait_cp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___timedwait github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___timedwait
func F___timedwait(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___pthread_mutex_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___pthread_mutex_lock
func F___pthread_mutex_lock(m *base.Module, l0 int32) int32

//go:linkname F___wait github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wait
func F___wait(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___lockfile github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___lockfile
func F___lockfile(m *base.Module, l0 int32) int32

//go:linkname F___unlockfile github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___unlockfile
func F___unlockfile(m *base.Module, l0 int32)

//go:linkname F___lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lock
func F___lock(m *base.Module, l0 int32)

//go:linkname F___unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___unlock
func F___unlock(m *base.Module, l0 int32)

//go:linkname F___stdio_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___stdio_exit
func F___stdio_exit(m *base.Module)

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F_vfprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_vfprintf
func F_vfprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F_sched_yield github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sched_yield
func F_sched_yield(m *base.Module)

//go:linkname F__Exit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Exit
func F__Exit(m *base.Module, l0 int32)

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___libc_sigaction github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___libc_sigaction
func F___libc_sigaction(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___block_all_sigs github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___block_all_sigs
func F___block_all_sigs(m *base.Module)

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_aligned_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_aligned_alloc
func F_aligned_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strcpy
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getcwd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getcwd
func F_getcwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasilibc_nocwd_openat_nomode github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasilibc_nocwd_openat_nomode
func F___wasilibc_nocwd_openat_nomode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_qsort
func F_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F___udivti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___udivti3
func F___udivti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)

//go:linkname F___multi3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___multi3
func F___multi3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_stat
func F_stat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F_mkdir github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mkdir
func F_mkdir(m *base.Module, l0 int32) int32

//go:linkname F_opendir github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_opendir
func F_opendir(m *base.Module, l0 int32) int32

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

//go:linkname F___wrap_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_pread
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wrap_pwrite
func F___wrap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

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

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10__cxxabiv129__pointer_to_member_type_info16can_catch_nestedEPKNS_16__shim_type_infoE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10__cxxabiv129__pointer_to_member_type_info16can_catch_nestedEPKNS_16__shim_type_infoE
func F__ZNK10__cxxabiv129__pointer_to_member_type_info16can_catch_nestedEPKNS_16__shim_type_infoE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___cxa_allocate_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_allocate_exception
func F___cxa_allocate_exception(m *base.Module, l0 int32) int32

//go:linkname F___cxa_free_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_free_exception
func F___cxa_free_exception(m *base.Module, l0 int32)

//go:linkname F___cxa_throw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___cxa_throw
func F___cxa_throw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_begin_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_begin_catch
func F___cxa_begin_catch(m *base.Module, l0 int32) int32

//go:linkname F___cxa_end_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___cxa_end_catch
func F___cxa_end_catch(m *base.Module)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_increment_exception_refcount github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_increment_exception_refcount
func F___cxa_increment_exception_refcount(m *base.Module, l0 int32)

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

//go:linkname F_pthread_cond_wait github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pthread_cond_wait
func F_pthread_cond_wait(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_broadcast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pthread_cond_broadcast
func F_pthread_cond_broadcast(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_acquire github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_guard_acquire
func F___cxa_guard_acquire(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_release github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_guard_release
func F___cxa_guard_release(m *base.Module, l0 int32)

//go:linkname F___cxa_guard_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___cxa_guard_abort
func F___cxa_guard_abort(m *base.Module, l0 int32)

//go:linkname F_wmemchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wmemchr
func F_wmemchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___toread github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___toread
func F___toread(m *base.Module, l0 int32) int32

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___floatscan github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___floatscan
func F___floatscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F_swprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_swprintf
func F_swprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__221__throw_runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__221__throw_runtime_errorEPKc
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc
func F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_
func F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNKSt3__212__do_message7messageEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNKSt3__212__do_message7messageEi
func F__ZNKSt3__212__do_message7messageEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNKSt3__215error_condition7messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__215error_condition7messageEv
func F__ZNKSt3__215error_condition7messageEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212system_errorC2ENS_10error_codeEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212system_errorC2ENS_10error_codeEPKc
func F__ZNSt3__212system_errorC2ENS_10error_codeEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__220__throw_system_errorEiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__220__throw_system_errorEiPKc
func F__ZNSt3__220__throw_system_errorEiPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pthread_mutex_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pthread_mutex_destroy
func F_pthread_mutex_destroy(m *base.Module, l0 int32) int32

//go:linkname F_pthread_cond_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pthread_cond_destroy
func F_pthread_cond_destroy(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variableD2Ev
func F__ZNSt3__218condition_variableD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__25mutexD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__25mutexD2Ev
func F__ZNSt3__25mutexD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_pthread_cond_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pthread_cond_signal
func F_pthread_cond_signal(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_trywrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___pthread_rwlock_trywrlock
func F___pthread_rwlock_trywrlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_rwlock_unlock
func F___pthread_rwlock_unlock(m *base.Module, l0 int32)

//go:linkname F___pthread_rwlock_rdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_rdlock
func F___pthread_rwlock_rdlock(m *base.Module, l0 int32)

//go:linkname F___pthread_join github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_join
func F___pthread_join(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt13exception_ptrD2Ev
func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZSt17rethrow_exceptionSt13exception_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt17rethrow_exceptionSt13exception_ptr
func F__ZSt17rethrow_exceptionSt13exception_ptr(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212future_errorC2ENS_10error_codeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212future_errorC2ENS_10error_codeE
func F__ZNSt3__212future_errorC2ENS_10error_codeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr
func F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26futureIvEC2EPNS_17__assoc_sub_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26futureIvEC2EPNS_17__assoc_sub_stateE
func F__ZNSt3__26futureIvEC2EPNS_17__assoc_sub_stateE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__215__thread_structC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215__thread_structC2Ev
func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__215__thread_structD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__thread_structD2Ev
func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variable10notify_oneEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218condition_variable10notify_oneEv
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26chrono12steady_clock3nowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26chrono12steady_clock3nowEv
func F__ZNSt3__26chrono12steady_clock3nowEv(m *base.Module) int64

//go:linkname F___original_main github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___original_main
func F___original_main(m *base.Module) int32

//go:linkname F__ZN7Manager4emitE5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager4emitE5Frame
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager13statsUnlockedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7Manager13statsUnlockedEv
func F__ZN7Manager13statsUnlockedEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_length_errorB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__220__throw_length_errorB8ne200100EPKc
func F__ZNSt3__220__throw_length_errorB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_fcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fcvt
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_coll_lexem_next github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_coll_lexem_next
func F_my_coll_lexem_next(m *base.Module, l0 int32)

//go:linkname F_my_coll_parser_scan_character_list github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_coll_parser_scan_character_list
func F_my_coll_parser_scan_character_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_generic github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_generic
func F_my_uca_scanner_next_generic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_ucs2
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnxfrm_nopad_onelevel_ucs2
func F_my_uca_strnxfrm_nopad_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_uca_strnxfrm_nopad_onelevel_utf8mb4
func F_my_uca_strnxfrm_nopad_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_utf32
func F_my_uca_scanner_next_utf32(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_utf16
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnncollsp_onelevel_utf16
func F_my_uca_strnncollsp_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_wildcmp_utf8mb4_general_ci_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_wildcmp_utf8mb4_general_ci_impl
func F_my_wildcmp_utf8mb4_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_error_unregister github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_error_unregister
func F_my_error_unregister(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_interval_timer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_interval_timer
func F_my_interval_timer(m *base.Module) int64

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_once_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_once_alloc
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_virtual_mem_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_virtual_mem_commit
func F_my_virtual_mem_commit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_init_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_alloc_root
func F_init_alloc_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_alloc_root
func F_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_multi_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_multi_alloc_root
func F_multi_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_free_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_free_root
func F_free_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F_strdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strdup_root
func F_strdup_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strmake_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake_root
func F_strmake_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_memdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_memdup_root
func F_memdup_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_mem_root_dynamic_array_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mem_root_dynamic_array_init
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_my_hash_sort github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_hash_sort
func F_my_hash_sort(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_hash_free
func F_my_hash_free(m *base.Module, l0 int32)

//go:linkname F_my_hash_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_hash_reset
func F_my_hash_reset(m *base.Module, l0 int32)

//go:linkname F_my_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_hash_search
func F_my_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_first github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_hash_first
func F_my_hash_first(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_insert
func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fstat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fstat
func F_fstat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_dirend github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_dirend
func F_my_dirend(m *base.Module, l0 int32)

//go:linkname F_my_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_stat
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_open github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_open
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_register_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_register_filename
func F_my_register_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_close github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_close
func F_my_close(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_read
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_free_charsets github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_free_charsets
func F_free_charsets(m *base.Module)

//go:linkname F_get_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_charset
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_collation_get_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_collation_get_by_name
func F_my_collation_get_by_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_resolve_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_resolve_collation
func F_resolve_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_end github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_end
func F_my_end(m *base.Module, l0 int32)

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

//go:linkname F_my_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_strdup
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_strndup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_strndup
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_xml_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_xml_parse
func F_my_xml_parse(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_xml_parser_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_xml_parser_free
func F_my_xml_parser_free(m *base.Module, l0 int32)

//go:linkname F_my_string_metadata_get github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_string_metadata_get
func F_my_string_metadata_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_string_repertoire github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_string_repertoire
func F_my_string_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_wc_to_printable_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_wc_to_printable_ex
func F_my_wc_to_printable_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_convert_fix github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_convert_fix
func F_my_convert_fix(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_ll2str github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ll2str
func F_ll2str(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_process_str_arg github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_process_str_arg
func F_process_str_arg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_vfscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_vfscanf
func F_vfscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sscanf
func F_sscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strncpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strncpy
func F_strncpy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_BufferStoreCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_BufferStoreCRL
func F_BufferStoreCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_CRL_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_CRL_dup
func F_wolfSSL_X509_CRL_dup(m *base.Module, l0 int32) int32

//go:linkname F_LoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_LoadCRL
func F_LoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_IsTLS github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_IsTLS
func F_IsTLS(m *base.Module, l0 int32) int32

//go:linkname F_IsAtLeastTLSv1_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_IsAtLeastTLSv1_3
func F_IsAtLeastTLSv1_3(m *base.Module, l0 int32) int32

//go:linkname F_AllocateSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_AllocateSuites
func F_AllocateSuites(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL_Ctx
func F_InitSSL_Ctx(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL_Ctx
func F_FreeSSL_Ctx(m *base.Module, l0 int32)

//go:linkname F_FreeCiphersSide github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeCiphersSide
func F_FreeCiphersSide(m *base.Module, l0 int32)

//go:linkname F_InitSuitesHashSigAlgo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_InitSuitesHashSigAlgo
func F_InitSuitesHashSigAlgo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_AllocateCtxSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocateCtxSuites
func F_AllocateCtxSuites(m *base.Module, l0 int32) int32

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_InitSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL
func F_InitSSL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL
func F_FreeSSL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_CopyBaseEntry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CopyBaseEntry
func F_CopyBaseEntry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ProcessReplyEx github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ProcessReplyEx
func F_ProcessReplyEx(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BuildMsgOrHashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildMsgOrHashOutput
func F_BuildMsgOrHashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SendData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendData
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_local_GetRecordSize github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_local_GetRecordSize
func F_wolfssl_local_GetRecordSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ERR_reason_error_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ERR_reason_error_string
func F_wolfSSL_ERR_reason_error_string(m *base.Module, l0 int32) int32

//go:linkname F_SetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetErrorString
func F_SetErrorString(m *base.Module, l0 int32, l1 int32)

//go:linkname F_GetCipherNameInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetCipherNameInternal
func F_GetCipherNameInternal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetCipherList_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SetCipherList_ex
func F_SetCipherList_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetCipherSpec github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_GetCipherSpec
func F_GetCipherSpec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_StoreKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_StoreKeys
func F_StoreKeys(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_DeriveKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DeriveKeys
func F_DeriveKeys(m *base.Module, l0 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_UseSupportedCurve
func F_TLSX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_PopulateSupportedGroups github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_PopulateSupportedGroups
func F_TLSX_PopulateSupportedGroups(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_UsePointFormat github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_UsePointFormat
func F_TLSX_UsePointFormat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_KeyShare_Use github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_TLSX_KeyShare_Use
func F_TLSX_KeyShare_Use(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_TLSX_GetSize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_GetSize
func F_TLSX_GetSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_WriteRequest github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_TLSX_WriteRequest
func F_TLSX_WriteRequest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfTLSv1_client_method_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfTLSv1_client_method_ex
func F_wolfTLSv1_client_method_ex(m *base.Module, l0 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F_fseek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fseek
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_CTX_free
func F_wolfSSL_EVP_PKEY_CTX_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_free
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_free
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_DH_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_DH_free
func F_wolfSSL_DH_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EVP_PKEY_CTX_new_id github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_PKEY_CTX_new_id
func F_wolfSSL_EVP_PKEY_CTX_new_id(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_derive_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_PKEY_derive_init
func F_wolfSSL_EVP_PKEY_derive_init(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_derive github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_PKEY_derive
func F_wolfSSL_EVP_PKEY_derive(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_EvpMd2MacType github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_EvpMd2MacType
func F_EvpMd2MacType(m *base.Module, l0 int32) int32

//go:linkname F_ec_point_external_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_external_set
func F_ec_point_external_set(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_salt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_salt
func F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_salt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_key
func F_wolfSSL_EVP_PKEY_CTX_set1_hkdf_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_add1_hkdf_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_EVP_PKEY_CTX_add1_hkdf_info
func F_wolfSSL_EVP_PKEY_CTX_add1_hkdf_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_RSA_private_decrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_RSA_private_decrypt
func F_wolfSSL_RSA_private_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_RSA_sign_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_RSA_sign_mgf
func F_wolfSSL_RSA_sign_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ECC_populate_EVP_PKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ECC_populate_EVP_PKEY
func F_ECC_populate_EVP_PKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BN_bin2bn github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BN_bin2bn
func F_wolfSSL_BN_bin2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_set_iv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EVP_CIPHER_CTX_set_iv
func F_wolfSSL_EVP_CIPHER_CTX_set_iv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_get_hashinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EVP_get_hashinfo
func F_wolfSSL_EVP_get_hashinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_POINT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EC_POINT_free
func F_wolfSSL_EC_POINT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_SHA_Transform github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_SHA_Transform
func F_wolfSSL_SHA_Transform(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_Init
func F_wolfSSL_Init(m *base.Module) int32

//go:linkname F_wolfSSL_CTX_load_verify_buffer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_CTX_load_verify_buffer_ex
func F_wolfSSL_CTX_load_verify_buffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_AddCA github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AddCA
func F_AddCA(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_SESSION_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_SESSION_dup
func F_wolfSSL_SESSION_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_free
func F_wolfSSL_X509_free(m *base.Module, l0 int32)

//go:linkname F_add_to_ca_names_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_add_to_ca_names_list
func F_add_to_ca_names_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_STORE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_free
func F_wolfSSL_X509_STORE_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_MEMORY_read github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_BIO_MEMORY_read
func F_wolfSSL_BIO_MEMORY_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ASN1_OBJECT_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ASN1_OBJECT_dup
func F_wolfSSL_ASN1_OBJECT_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_free
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_STRING_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_copy
func F_wolfSSL_ASN1_STRING_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_set github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_set
func F_wolfSSL_ASN1_STRING_set(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_RAND_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RAND_bytes
func F_wolfSSL_RAND_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_der_write_to_file_as_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_der_write_to_file_as_pem
func F_der_write_to_file_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_read_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_read_bio
func F_wolfssl_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pk_bn_field_print_fp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pk_bn_field_print_fp
func F_pk_bn_field_print_fp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_dhparams_read_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_dhparams_read_pem
func F_wolfssl_dhparams_read_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_EC_POINT_set_affine_coordinates_GFp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EC_POINT_set_affine_coordinates_GFp
func F_wolfSSL_EC_POINT_set_affine_coordinates_GFp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ec_point_convert_to_affine github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_convert_to_affine
func F_ec_point_convert_to_affine(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_EC_POINT_point2oct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_POINT_point2oct
func F_wolfSSL_EC_POINT_point2oct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_ERR_put_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ERR_put_error
func F_wolfSSL_ERR_put_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wolfSSL_BIO_get_len github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_get_len
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_GENERAL_NAME_dup
func F_wolfSSL_GENERAL_NAME_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_Cleanup
func F_wolfSSL_Cleanup(m *base.Module) int32

//go:linkname F_wolfSSL_negotiate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_negotiate
func F_wolfSSL_negotiate(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Rehandshake github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_Rehandshake
func F_wolfSSL_Rehandshake(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CTX_use_certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_CTX_use_certificate
func F_wolfSSL_CTX_use_certificate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_push github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_sk_X509_push
func F_wolfSSL_sk_X509_push(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_set_tmp_dh
func F_wolfssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfssl_ctx_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_ctx_set_tmp_dh
func F_wolfssl_ctx_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_CTX_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_CTX_set_tmp_dh
func F_wolfSSL_CTX_set_tmp_dh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ws_ctx_ssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ws_ctx_ssl_set_tmp_dh
func F_ws_ctx_ssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_parse_cipher_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_parse_cipher_list
func F_wolfSSL_parse_cipher_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_ctrl_pending github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_ctrl_pending
func F_wolfSSL_BIO_ctrl_pending(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_get_ext_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_X509_get_ext_count
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_set_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_X509_set_ext
func F_wolfSSL_X509_set_ext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_new_ex
func F_wolfSSL_X509_new_ex(m *base.Module, l0 int32) int32

//go:linkname F_X509PrintSignature_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_X509PrintSignature_ex
func F_X509PrintSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfssl_x509_make_der github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfssl_x509_make_der
func F_wolfssl_x509_make_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_x509_name_entry_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_x509_name_entry_set
func F_wolfssl_x509_name_entry_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_x509_get1_aia_by_method github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_x509_get1_aia_by_method
func F_x509_get1_aia_by_method(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_set_subject_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_set_subject_name
func F_wolfSSL_X509_set_subject_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_set_issuer_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_set_issuer_name
func F_wolfSSL_X509_set_issuer_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_STORE_CTX_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_STORE_CTX_new_ex
func F_wolfSSL_X509_STORE_CTX_new_ex(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_STORE_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_CTX_free
func F_wolfSSL_X509_STORE_CTX_free(m *base.Module, l0 int32)

//go:linkname F_SendTls13ClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SendTls13ClientHello
func F_SendTls13ClientHello(m *base.Module, l0 int32) int32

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

//go:linkname F_wc_AesEcbEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesEcbEncrypt
func F_wc_AesEcbEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesGcmEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AesGcmEncrypt
func F_wc_AesGcmEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SizeASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SizeASN_Items
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetASN_Items
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetASN_Items
func F_GetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_DecodeRsaPssParams github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DecodeRsaPssParams
func F_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DecodeAsymKey_Assign github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeAsymKey_Assign
func F_DecodeAsymKey_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_CheckPrivateKeyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CheckPrivateKeyCert
func F_wc_CheckPrivateKeyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_GetKeyOID github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_GetKeyOID
func F_wc_GetKeyOID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_EncryptPKCS8Key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_EncryptPKCS8Key_ex
func F_wc_EncryptPKCS8Key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_DecryptPKCS8Key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_DecryptPKCS8Key
func F_wc_DecryptPKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_EncryptContent github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_EncryptContent
func F_EncryptContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_AltNameDup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AltNameDup
func F_AltNameDup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ExtractDate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ExtractDate
func F_ExtractDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Time github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Time
func F_wc_Time(m *base.Module, l0 int32) int64

//go:linkname F_DecodeExtensionType github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeExtensionType
func F_DecodeExtensionType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_EccPublicKeyDecode github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_EccPublicKeyDecode
func F_wc_EccPublicKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CheckCertSignature_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_CheckCertSignature_ex
func F_CheckCertSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_FreeSignerTable github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_FreeSignerTable
func F_FreeSignerTable(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AllocCopyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_AllocCopyDer
func F_AllocCopyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_EncryptedInfoGet github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_EncryptedInfoGet
func F_wc_EncryptedInfoGet(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_EncryptedInfoParse github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_EncryptedInfoParse
func F_wc_EncryptedInfoParse(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_AddSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AddSignature
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MakeSignature
func F_MakeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_StoreECC_DSA_Sig github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_StoreECC_DSA_Sig
func F_StoreECC_DSA_Sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_BuildEccKeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_BuildEccKeyDer
func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_Base64_Decode github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Base64_Decode
func F_Base64_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_Base16_Decode github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_Base16_Decode
func F_Base16_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DesSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DesSetKey
func F_DesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wc_Des_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Des_CbcEncrypt
func F_wc_Des_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Des_CbcDecrypt
func F_wc_Des_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des3_CbcEncrypt
func F_wc_Des3_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Des3_CbcDecrypt
func F_wc_Des3_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F__DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__DhSetKey
func F__DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ecc_projective_add_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ecc_projective_add_point
func F__ecc_projective_add_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ecc_map_ex
func F_ecc_map_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ecc_mulmod
func F_ecc_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_shared_secret_gen_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_shared_secret_gen_sync
func F_wc_ecc_shared_secret_gen_sync(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_point_is_on_curve github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_point_is_on_curve
func F_wc_ecc_point_is_on_curve(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_point_is_at_infinity github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_point_is_at_infinity
func F_wc_ecc_point_is_at_infinity(m *base.Module, l0 int32) int32

//go:linkname F_ecc_make_pub_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ecc_make_pub_ex
func F_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ecc_make_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ecc_make_key_ex
func F__ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_sign_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_sign_hash
func F_wc_ecc_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_import_x963_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_import_x963_ex2
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_sign_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ed25519_sign_msg_ex
func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ed25519_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_check_key
func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ed25519_import_private_only github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ed25519_import_private_only
func F_wc_ed25519_import_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ed25519_import_private_key
func F_wc_ed25519_import_private_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_fe_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_fe_1
func F_fe_1(m *base.Module, l0 int32)

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_frombytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_frombytes
func F_fe_frombytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_isnegative github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fe_isnegative
func F_fe_isnegative(m *base.Module, l0 int32) int32

//go:linkname F_ge_compress_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ge_compress_key
func F_ge_compress_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ge_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_tobytes
func F_ge_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ge_scalarmult_base github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_scalarmult_base
func F_ge_scalarmult_base(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_HmacSetKey_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacSetKey_ex
func F_wc_HmacSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_HmacKeyHashUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HmacKeyHashUpdate
func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_GetErrorNodeErr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_GetErrorNodeErr
func F_wc_GetErrorNodeErr(m *base.Module) int32

//go:linkname F_WOLFSSL_ERROR_LINE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_WOLFSSL_ERROR_LINE
func F_WOLFSSL_ERROR_LINE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_Md5Update github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Update
func F_wc_Md5Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Transform_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Transform_1
func F_Transform_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_Md5Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Final
func F_wc_Md5Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitMd5 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_InitMd5
func F_wc_InitMd5(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_freeSafe github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_freeSafe
func F_freeSafe(m *base.Module, l0 int32)

//go:linkname F_wc_d2i_PKCS12 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_d2i_PKCS12
func F_wc_d2i_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PBKDF1_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_PBKDF1_ex
func F_wc_PBKDF1_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_PBKDF1 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_PBKDF1
func F_wc_PBKDF1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_PBKDF2_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_PBKDF2_ex
func F_wc_PBKDF2_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_PBKDF2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PBKDF2
func F_wc_PBKDF2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__InitRng
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_HealthTest_ex_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RNG_HealthTest_ex_internal
func F_wc_RNG_HealthTest_ex_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_FreeRsaKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_FreeRsaKey
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32

//go:linkname F_RsaPrivateDecryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_RsaPrivateDecryptEx
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_RsaSSL_VerifyInline github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_VerifyInline
func F_wc_RsaSSL_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_RsaSSL_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_Sign
func F_wc_RsaSSL_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaPSS_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaPSS_Sign
func F_wc_RsaPSS_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitSha github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha
func F_wc_InitSha(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha256Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha256Update
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha256Final
func F_wc_Sha256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Sha256Final
func F_Sha256Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha224Final
func F_wc_Sha224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha224 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_InitSha224
func F_wc_InitSha224(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitSha512_ex
func F_wc_InitSha512_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Update
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Sha512Final
func F_Sha512Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512Free
func F_wc_Sha512Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha384 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha384
func F_wc_InitSha384(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_InitSha512_2
func F_wc_InitSha512_2(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512_224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha512_224Final
func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512_224Free
func F_wc_Sha512_224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha512_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha512_3
func F_wc_InitSha512_3(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512_256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha512_256Final
func F_wc_Sha512_256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Poly1305SetKey
func F_wc_Poly1305SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Poly1305Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Poly1305Final
func F_wc_Poly1305Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305Update github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Poly1305Update
func F_wc_Poly1305Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Poly1305_Pad github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Poly1305_Pad
func F_wc_Poly1305_Pad(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305_EncodeSizes github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Poly1305_EncodeSizes
func F_wc_Poly1305_EncodeSizes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_SetIV github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Chacha_SetIV
func F_wc_Chacha_SetIV(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Chacha_SetKey
func F_wc_Chacha_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_FileLoad github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_FileLoad
func F_wc_FileLoad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_AesCbcDecryptWithKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesCbcDecryptWithKey
func F_wc_AesCbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_Des_CbcDecryptWithKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des_CbcDecryptWithKey
func F_wc_Des_CbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Des3_CbcDecryptWithKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Des3_CbcDecryptWithKey
func F_wc_Des3_CbcDecryptWithKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_HashGetDigestSize github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashGetDigestSize
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Hash_ex
func F_wc_Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Hash
func F_wc_Hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_PRF github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_PRF
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_PRF_TLS github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_PRF_TLS
func F_wc_PRF_TLS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_sp_init_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_init_size
func F_sp_init_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_init_multi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_init_multi
func F_sp_init_multi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_grow github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_grow
func F_sp_grow(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_clear
func F_sp_clear(m *base.Module, l0 int32)

//go:linkname F_sp_forcezero github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_forcezero
func F_sp_forcezero(m *base.Module, l0 int32)

//go:linkname F_sp_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_copy
func F_sp_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_leading_bit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_leading_bit
func F_sp_leading_bit(m *base.Module, l0 int32) int32

//go:linkname F_sp_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_set
func F_sp_set(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_cmp_d github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_cmp_d
func F_sp_cmp_d(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_sub
func F_sp_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_div_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_div_2
func F_sp_div_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_div github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_div
func F__sp_div(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_mulmod
func F_sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mulmod
func F__sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mont_red github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_mont_red
func F__sp_mont_red(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_sp_sqrmod github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_sqrmod
func F_sp_sqrmod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_to_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_to_unsigned_bin
func F_sp_to_unsigned_bin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_prime_is_prime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_prime_is_prime_ex
func F_sp_prime_is_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_prime_miller_rabin github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_prime_miller_rabin
func F_sp_prime_miller_rabin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_2048_sqr_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_sqr_36
func F_sp_2048_sqr_36(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_ModExp_2048 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_ModExp_2048
func F_sp_ModExp_2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_ModExp_1024 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_ModExp_1024
func F_sp_ModExp_1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_3072_mont_reduce_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_mont_reduce_112
func F_sp_3072_mont_reduce_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_3072_add_56
func F_sp_3072_add_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_3072_norm_56
func F_sp_3072_norm_56(m *base.Module, l0 int32)

//go:linkname F_sp_3072_sub_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sub_112
func F_sp_3072_sub_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_add_112
func F_sp_3072_add_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_224 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_norm_224
func F_sp_3072_norm_224(m *base.Module, l0 int32)

//go:linkname F_sp_3072_mul_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mul_56
func F_sp_3072_mul_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_mod_exp_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mod_exp_56
func F_sp_3072_mod_exp_56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_3072_mod_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mod_56
func F_sp_3072_mod_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_ModExp_3072 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_ModExp_3072
func F_sp_ModExp_3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_ModExp_1536 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_ModExp_1536
func F_sp_ModExp_1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_4096_mul_27 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_mul_27
func F_sp_4096_mul_27(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_ModExp_4096 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_ModExp_4096
func F_sp_ModExp_4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___funcs_on_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___funcs_on_exit
func F___funcs_on_exit(m *base.Module)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_json_handle_esc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_handle_esc
func F_json_handle_esc(m *base.Module, l0 int32) int32

//go:linkname F_json_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_read_value
func F_json_read_value(m *base.Module, l0 int32) int32

//go:linkname F_json_scan_next github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_scan_next
func F_json_scan_next(m *base.Module, l0 int32) int32

//go:linkname F_json_skip_to_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_skip_to_level
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_level_and_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_json_skip_level_and_count
func F_json_skip_level_and_count(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_skip_key
func F_json_skip_key(m *base.Module, l0 int32) int32

//go:linkname F_json_key_matches github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_key_matches
func F_json_key_matches(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_handle_match github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_handle_match
func F_handle_match(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_smart_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_smart_read_value
func F_smart_read_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strrchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strrchr
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_fopen
func F_my_fopen(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_freopen github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_freopen
func F_my_freopen(m *base.Module, l0 int32) int32

//go:linkname F_my_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fclose
func F_my_fclose(m *base.Module, l0 int32, l1 int32)

//go:linkname F_find_type_eol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_type_eol
func F_find_type_eol(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_free_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_free_defaults
func F_free_defaults(m *base.Module, l0 int32)

//go:linkname F_my_multi_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_seek
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64

//go:linkname F_my_tell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_tell
func F_my_tell(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_my_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_write
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_chsize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_chsize
func F_my_chsize(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_my_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_delete
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_create_temp_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_create_temp_file
func F_create_temp_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pread
func F_my_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_my_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pwrite
func F_my_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_init_io_cache_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_init_io_cache_ext
func F_init_io_cache_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32

//go:linkname F_end_slave_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_end_slave_io_cache
func F_end_slave_io_cache(m *base.Module, l0 int32)

//go:linkname F_reinit_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_reinit_io_cache
func F_reinit_io_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_b_flush_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_b_flush_io_cache
func F_my_b_flush_io_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__my_b_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_write
func F__my_b_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_list_add github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_add
func F_list_add(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_list_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_delete
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unreg_request_1
func F_unreg_request_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_unlink_hash_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_unlink_hash_1
func F_unlink_hash_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_init_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_init_key_cache
func F_init_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_flush_key_blocks_int github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_flush_key_blocks_int
func F_flush_key_blocks_int(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_dispose
func F__mi_dispose(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_kpointer
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_delete_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_queue
func F_delete_queue(m *base.Module, l0 int32)

//go:linkname F_queue_remove github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_queue_remove
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__downheap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__downheap
func F__downheap(m *base.Module, l0 int32, l1 int32)

//go:linkname F__mi_read_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_read_cache
func F__mi_read_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_pack
func F__mi_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_write_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_write_dynamic_record_1
func F_write_dynamic_record_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__mi_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_enlarge_root
func F__mi_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_d_search_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_d_search_1
func F_d_search_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_my_msync github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_msync
func F_my_msync(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_lock_database
func F_mi_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_readinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_readinfo
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_reset
func F_mi_reset(m *base.Module, l0 int32) int32

//go:linkname F_rtree_add_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_rtree_add_key
func F_rtree_add_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_rtree_set_key_mbr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_rtree_set_key_mbr
func F_rtree_set_key_mbr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_read_dsk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_state_info_read_dsk
func F_mi_state_info_read_dsk(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_keyseg_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_keyseg_write
func F_mi_keyseg_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_uniquedef_write github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_uniquedef_write
func F_mi_uniquedef_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_close github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_close
func F_mi_close(m *base.Module, l0 int32) int32

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_redel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_redel
func F_my_redel(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_b_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_b_pread
func F_my_b_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_my_b_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_gets
func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_create_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_create_with_symlink
func F_my_create_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_rename_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_rename_with_symlink
func F_my_rename_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_handler_delete_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_handler_delete_with_symlink
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_rnext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_rnext
func F_mi_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_records_in_range github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_records_in_range
func F_mi_records_in_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F__mi_report_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_report_crashed
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_lf_dynarray_init github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_lf_dynarray_init
func F_lf_dynarray_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_dynarray_lvalue github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lf_dynarray_lvalue
func F_lf_dynarray_lvalue(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_lf_dynarray_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_lf_dynarray_iterate
func F_lf_dynarray_iterate(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_hash_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_destroy
func F_lf_hash_destroy(m *base.Module, l0 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS
func F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E
func F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_hash_search
func F_lf_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_ft_simple_get_word
func F_maria_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_make_lock_and_pin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_lock_and_pin
func F_make_lock_and_pin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_delete_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pagecache_delete_internal
func F_pagecache_delete_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_flush_pagecache_blocks_with_filter github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pagecache_blocks_with_filter
func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_find_longest_bitstream_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_find_longest_bitstream_2
func F_find_longest_bitstream_2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_make_quick_table_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_quick_table_2
func F_make_quick_table_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_maria_close github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_close
func F_maria_close(m *base.Module, l0 int32) int32

//go:linkname F_my_rnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_rnd
func F_my_rnd(m *base.Module, l0 int32) float64

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_ma_service_thread_control_end github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ma_service_thread_control_end
func F_ma_service_thread_control_end(m *base.Module, l0 int32)

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_create_first github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_bitmap_create_first
func F__ma_bitmap_create_first(m *base.Module, l0 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_write_keypage
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_dispose
func F__ma_dispose(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ma_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_new
func F__ma_new(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ma_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_index
func F__ma_check_index(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_search
func F__ma_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_dpointer
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_get_last_key
func F__ma_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_search_next
func F__ma_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_check_unique github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_unique
func F__ma_check_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_unique_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unique_hash
func F__ma_unique_hash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ck_delete
func F__ma_ck_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_remove_key_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_remove_key_2
func F_remove_key_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ma_log_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_log_delete
func F__ma_log_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_del_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_del_2
func F_del_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F_underflow_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_underflow_2
func F_underflow_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ma_ft_add github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ft_add
func F__ma_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ft_del
func F__ma_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_enlarge_root
func F__ma_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_insert
func F__ma_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ma_log_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_log_new
func F__ma_log_new(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_split_page github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_split_page
func F__ma_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ma_log_change github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_log_change
func F__ma_log_change(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_delete_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_rtree_delete_key
func F_maria_rtree_delete_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_set_key_mbr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rtree_set_key_mbr
func F_maria_rtree_set_key_mbr(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_maria_rtree_find_first github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_rtree_find_first
func F_maria_rtree_find_first(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_rtree_find_req github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rtree_find_req
func F_maria_rtree_find_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_write_clr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_clr
func F__ma_write_clr(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_log_add github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_log_add
func F__ma_log_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_delete_all_rows
func F_maria_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_buffer_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_buffer_flush
func F_translog_buffer_flush(m *base.Module, l0 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_translog_page_next github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_page_next
func F_translog_page_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_translog_soft_sync_start github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_soft_sync_start
func F_translog_soft_sync_start(m *base.Module)

//go:linkname F__ma_update_state_lsns_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_update_state_lsns_sub
func F__ma_update_state_lsns_sub(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ma_crypt_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ma_crypt_free
func F_ma_crypt_free(m *base.Module, l0 int32)

//go:linkname F_sp_get_geometry_mbr_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_get_geometry_mbr_2
func F_sp_get_geometry_mbr_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_scan_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_scan_init
func F_maria_scan_init(m *base.Module, l0 int32) int32

//go:linkname F_maria_scan_end github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_scan_end
func F_maria_scan_end(m *base.Module, l0 int32)

//go:linkname F__ma_open_datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_open_datafile
func F__ma_open_datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_state_info_write_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_state_info_write_sub
func F__ma_state_info_write_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_keydef_write github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_keydef_write
func F__ma_keydef_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_columndef_write github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_columndef_write
func F__ma_columndef_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_enable_indexes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_enable_indexes
func F_maria_enable_indexes(m *base.Module, l0 int32) int32

//go:linkname F__ma_find_writepos github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_find_writepos
func F__ma_find_writepos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_write_part_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_write_part_record
func F__ma_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_get_block_info
func F__ma_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_unlink_deleted_block_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_unlink_deleted_block_2
func F_unlink_deleted_block_2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_delete_dynamic_record_2
func F_delete_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ma_pack_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_pack_key
func F__ma_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ma_put_key_in_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_put_key_in_record
func F__ma_put_key_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ma_check_index_cond_real github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ma_check_index_cond_real
func F_ma_check_index_cond_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_update_tmp_file_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_update_tmp_file_size
func F__ma_update_tmp_file_size(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_ma_yield_and_check_if_killed github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_yield_and_check_if_killed
func F_ma_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_tmp_disable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_tmp_disable_logging_for_table
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_reenable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_reenable_logging_for_table
func F__ma_reenable_logging_for_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F__ma_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_print_key
func F__ma_print_key(m *base.Module, l0 int32, l1 int32)

//go:linkname F_initialize_variables_for_repair github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_initialize_variables_for_repair
func F_initialize_variables_for_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_maria_filecopy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_filecopy
func F_maria_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_create_new_data_handle github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_create_new_data_handle
func F_create_new_data_handle(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sort_get_next_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sort_get_next_record_2
func F_sort_get_next_record_2(m *base.Module, l0 int32) int32

//go:linkname F__ma_sort_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_sort_write_record
func F__ma_sort_write_record(m *base.Module, l0 int32) int32

//go:linkname F_maria_write_data_suffix github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_write_data_suffix
func F_maria_write_data_suffix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_flush_table_files_before_swap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_flush_table_files_before_swap
func F__ma_flush_table_files_before_swap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_rrnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_rrnd
func F_maria_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_search_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_search_pos
func F__ma_search_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) float64

//go:linkname F__ftb_climb_the_tree_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ftb_climb_the_tree_2
func F__ftb_climb_the_tree_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_ft_boolean_find_relevance github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_ft_boolean_find_relevance
func F_maria_ft_boolean_find_relevance(m *base.Module, l0 int32, l1 int32, l2 int32) float32

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_print_info
func F__ma_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_check_print_warning
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt
func F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb
func F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8ha_maria15implicit_commitEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8ha_maria15implicit_commitEP3THDb
func F__ZN8ha_maria15implicit_commitEP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPmLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPmLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPmLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPxLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPxLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPxLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_
func F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPdLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPdLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPdLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_rw_pr_wrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_rw_pr_wrlock
func F_rw_pr_wrlock(m *base.Module, l0 int32)

//go:linkname F_rw_pr_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_rw_pr_unlock
func F_rw_pr_unlock(m *base.Module, l0 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__Z15set_current_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15set_current_thdP3THD
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZL27recalculate_thread_id_rangePyS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL27recalculate_thread_id_rangePyS_
func F__ZL27recalculate_thread_id_rangePyS_(m *base.Module)

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_calc_days_in_year github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_calc_days_in_year
func F_calc_days_in_year(m *base.Module, l0 int32) int32

//go:linkname F_str_to_datetime_or_date_body github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_str_to_datetime_or_date_body
func F_str_to_datetime_or_date_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_str_to_DDhhmmssff_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_str_to_DDhhmmssff_internal
func F_str_to_DDhhmmssff_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_calc_daynr github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_calc_daynr
func F_calc_daynr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fmt_usec github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fmt_usec
func F_fmt_usec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_number_to_time_only github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_time_only
func F_number_to_time_only(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_execute github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_execute
func F_execute(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_finish_client_errs github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_finish_client_errs
func F_finish_client_errs(m *base.Module)

//go:linkname F_set_mysql_extended_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_set_mysql_extended_error
func F_set_mysql_extended_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_cli_safe_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_cli_safe_read
func F_cli_safe_read(m *base.Module, l0 int32) int32

//go:linkname F_cli_safe_read_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_cli_safe_read_reallen
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_end_server github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_server
func F_end_server(m *base.Module, l0 int32)

//go:linkname F_mysql_reconnect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mysql_reconnect
func F_mysql_reconnect(m *base.Module, l0 int32) int32

//go:linkname F_mysql_store_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_store_result
func F_mysql_store_result(m *base.Module, l0 int32) int32

//go:linkname F_mysql_load_plugin github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mysql_load_plugin
func F_mysql_load_plugin(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mysql_client_plugin_deinit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_client_plugin_deinit
func F_mysql_client_plugin_deinit(m *base.Module)

//go:linkname F_internal_str2dec github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_internal_str2dec
func F_internal_str2dec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_double2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_double2decimal
func F_double2decimal(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_bin2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_bin2decimal
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j
func F__Z26pos_in_interval_for_stringPK15charset_info_stPKhjS3_jS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) float64

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_
func F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx
func F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int32

//go:linkname F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi
func F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDPid11date_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8DatetimeC2EP3THDPid11date_mode_tj
func F__ZN8DatetimeC2EP3THDPid11date_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32

//go:linkname F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item
func F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj
func F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Field_blob5storeEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Field_blob5storeEPKcmPK15charset_info_st
func F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10Field_blob8sql_typeER6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Field_blob8sql_typeER6String
func F__ZNK10Field_blob8sql_typeER6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t
func F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN28Column_definition_attributes18set_length_and_decERK21Lex_length_and_dec_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN28Column_definition_attributes18set_length_and_decERK21Lex_length_and_dec_st
func F__ZN28Column_definition_attributes18set_length_and_decERK21Lex_length_and_dec_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Column_definition18fix_attributes_intEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Column_definition18fix_attributes_intEj
func F__ZN17Column_definition18fix_attributes_intEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj
func F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh
func F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Field27save_in_field_default_valueEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field27save_in_field_default_valueEb
func F__ZN5Field27save_in_field_default_valueEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field26register_field_in_read_mapEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field26register_field_in_read_mapEv
func F__ZN5Field26register_field_in_read_mapEv(m *base.Module, l0 int32)

//go:linkname F__Z17set_field_to_nullP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17set_field_to_nullP5Field
func F__Z17set_field_to_nullP5Field(m *base.Module, l0 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fill_window github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fill_window
func F_fill_window(m *base.Module, l0 int32)

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition13del_ren_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition13del_ren_tableEPKcS1_
func F__ZN12ha_partition13del_ren_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element
func F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ha_partition22start_part_bulk_insertEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition22start_part_bulk_insertEP3THDj
func F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12ha_partition28set_auto_increment_if_higherEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition28set_auto_increment_if_higherEP5Field
func F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb
func F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition25handle_ordered_index_scanEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition25handle_ordered_index_scanEPhb
func F__ZN12ha_partition25handle_ordered_index_scanEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition21handle_unordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition21handle_unordered_nextEPhb
func F__ZN12ha_partition21handle_unordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition19handle_ordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition19handle_ordered_nextEPhb
func F__ZN12ha_partition19handle_ordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv
func F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition7ft_readEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition7ft_readEPh
func F__ZN12ha_partition7ft_readEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition24calculate_key_hash_valueEPP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition24calculate_key_hash_valueEPP5Field
func F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m *base.Module, l0 int32) int64

//go:linkname F__Z9writefilePKcS0_S0_bPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9writefilePKcS0_S0_bPKhm
func F__Z9writefilePKcS0_S0_bPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb
func F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type
func F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12ha_checktypeP3THDP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12ha_checktypeP3THDP10handlertonb
func F__Z12ha_checktypeP3THDP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28ha_commit_checkpoint_requestPvPFvS_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28ha_commit_checkpoint_requestPvPFvS_E
func F__Z28ha_commit_checkpoint_requestPvPFvS_E(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26ha_disable_internal_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26ha_disable_internal_writesb
func F__Z26ha_disable_internal_writesb(m *base.Module, l0 int32)

//go:linkname F__Z10ha_recoverP7st_hashP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z10ha_recoverP7st_hashP11st_mem_root
func F__Z10ha_recoverP7st_hashP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b
func F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler16ha_external_lockEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler16ha_external_lockEP3THDi
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler15ha_keyread_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_keyread_timeEjmyy
func F__ZN7handler15ha_keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

//go:linkname F__ZN7handler25ha_keyread_clustered_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler25ha_keyread_clustered_timeEjmyy
func F__ZN7handler25ha_keyread_clustered_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

//go:linkname F__ZN7handler8ha_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler8ha_closeEv
func F__ZN7handler8ha_closeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11ha_rnd_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler11ha_rnd_nextEPh
func F__ZN7handler11ha_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler10ha_rnd_posEPhS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7handler10ha_rnd_posEPhS0_
func F__ZN7handler10ha_rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_index_initEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler13ha_index_initEjb
func F__ZN7handler13ha_index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function
func F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler13ha_index_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler13ha_index_nextEPh
func F__ZN7handler13ha_index_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_index_prevEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_index_prevEPh
func F__ZN7handler13ha_index_prevEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler14ha_index_firstEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler14ha_index_firstEPh
func F__ZN7handler14ha_index_firstEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_index_lastEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler13ha_index_lastEPh
func F__ZN7handler13ha_index_lastEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_index_next_sameEPhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler18ha_index_next_sameEPhPKhj
func F__ZN7handler18ha_index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler22ha_rnd_init_with_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler22ha_rnd_init_with_errorEb
func F__ZN7handler22ha_rnd_init_with_errorEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler21update_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler21update_auto_incrementEv
func F__ZN7handler21update_auto_incrementEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keyPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18print_keydup_errorP5TABLEP6st_keyPKcm
func F__Z18print_keydup_errorP5TABLEP6st_keyPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11print_errorEim github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler11print_errorEim
func F__ZN7handler11print_errorEim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11ha_truncateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler11ha_truncateEv
func F__ZN7handler11ha_truncateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb
func F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob
func F__ZN7handler29ha_commit_inplace_alter_tableEP5TABLEP18Alter_inplace_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_
func F__Z21ha_delete_table_forceP3THDPKcPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO
func F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb
func F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN21Discovered_table_list8add_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN21Discovered_table_list8add_fileEPKc
func F__ZN21Discovered_table_list8add_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb
func F__Z23ha_discover_table_namesP3THDPK25st_mysql_const_lex_stringP9st_my_dirP21Discovered_table_listb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler8ha_resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_resetEv
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler12ha_write_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12ha_write_rowEPKh
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__pcre2_xclass_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__pcre2_xclass_8
func F__pcre2_xclass_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_find_column github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_find_column
func F_find_column(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD
func F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type
func F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args
func F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_
func F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Arg_comparatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Arg_comparatorD2Ev
func F__ZN14Arg_comparatorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string
func F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Item_func_in13fix_in_vectorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_in13fix_in_vectorEv
func F__ZN12Item_func_in13fix_in_vectorEv(m *base.Module, l0 int32)

//go:linkname F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD
func F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_cond10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_cond10fix_fieldsEP3THDPP4Item
func F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti
func F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEP4Itemij github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Regexp_processor_pcre4execEP4Itemij
func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_equal8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_equal8containsEP5Field
func F__ZN10Item_equal8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_equal16merge_with_checkEP3THDPS_b github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_equal16merge_with_checkEP3THDPS_b
func F__ZN10Item_equal16merge_with_checkEP3THDPS_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb
func F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10Item_equal9get_firstEP13st_join_tableP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_equal9get_firstEP13st_join_tableP4Item
func F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z9cmp_itemsP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9cmp_itemsP4ItemS0_
func F__Z9cmp_itemsP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item16val_int_from_strEPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item16val_int_from_strEPi
func F__ZN4Item16val_int_from_strEPi(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN4Item21val_decimal_from_realEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item21val_decimal_from_realEP10my_decimal
func F__ZN4Item21val_decimal_from_realEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item24check_well_formed_resultEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item24check_well_formed_resultEP6Stringb
func F__ZN4Item24check_well_formed_resultEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item25save_in_field_no_warningsEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item25save_in_field_no_warningsEP5Fieldb
func F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12Item_splocal12get_variableEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Item_splocal12get_variableEP11sp_rcontext
func F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j
func F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK16Item_func_or_sum18check_fsp_or_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK16Item_func_or_sum18check_fsp_or_errorEv
func F__ZNK16Item_func_or_sum18check_fsp_or_errorEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK7Item_sp17func_name_cstringEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK7Item_sp17func_name_cstringEP3THDb
func F__ZNK7Item_sp17func_name_cstringEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN7Item_sp7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Item_sp7cleanupEv
func F__ZN7Item_sp7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_field8val_boolEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field8val_boolEv
func F__ZN10Item_field8val_boolEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_field10str_resultEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_field10str_resultEP6String
func F__ZN10Item_field10str_resultEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_field15val_bool_resultEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_field15val_bool_resultEv
func F__ZN10Item_field15val_bool_resultEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Item_intC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Item_intC2EP3THDPKcm
func F__ZN8Item_intC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_decimalC2EP3THDxb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_decimalC2EP3THDxb
func F__ZN12Item_decimalC2EP3THDxb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej
func F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_floatC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_floatC2EP3THDPKcm
func F__ZN10Item_floatC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm
func F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string10append_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string10append_hexEPKcj
func F__ZN13Binary_string10append_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet
func F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18resolve_const_itemP3THDPP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18resolve_const_itemP3THDPP4ItemS2_
func F__Z18resolve_const_itemP3THDPP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler
func F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE
func F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___rem_pio2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___rem_pio2
func F___rem_pio2(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F___tan github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___tan
func F___tan(m *base.Module, l0 float64, l1 float64, l2 int32) float64

//go:linkname F__ZN9Item_args15alloc_argumentsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Item_args15alloc_argumentsEP3THDj
func F__ZN9Item_args15alloc_argumentsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func39check_argument_types_traditional_scalarEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func39check_argument_types_traditional_scalarEjj
func F__ZNK9Item_func39check_argument_types_traditional_scalarEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func15quick_fix_fieldEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func15quick_fix_fieldEv
func F__ZN9Item_func15quick_fix_fieldEv(m *base.Module, l0 int32)

//go:linkname F__ZN9Item_func17fix_after_pulloutEP13st_select_lexPP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Item_func17fix_after_pulloutEP13st_select_lexPP4Itemb
func F__ZN9Item_func17fix_after_pulloutEP13st_select_lexPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL
func F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv
func F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type
func F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE
func F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Item_real_typecast22val_real_with_truncateEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_real_typecast22val_real_with_truncateEd
func F__ZN18Item_real_typecast22val_real_with_truncateEd(m *base.Module, l0 int32, l1 float64) float64

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Item_func_minus17fix_unsigned_flagEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Item_func_minus17fix_unsigned_flagEv
func F__ZN15Item_func_minus17fix_unsigned_flagEv(m *base.Module, l0 int32)

//go:linkname F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb
func F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14user_var_entry11val_decimalEPbP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14user_var_entry11val_decimalEPbP10my_decimal
func F__ZN14user_var_entry11val_decimalEPbP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_set_user_var5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_set_user_var5checkEb
func F__ZN22Item_func_set_user_var5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_set_user_var6updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var6updateEv
func F__ZN22Item_func_set_user_var6updateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_
func F__Z14get_system_varP3THD13enum_var_typePK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String6appendEPKcjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6String6appendEPKcjj
func F__ZN6String6appendEPKcjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd
func F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32

//go:linkname F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE
func F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base4initEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base4initEPv
func F__ZNSt3__28ios_base4initEPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base4swapERS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base4swapERS0_
func F__ZNSt3__28ios_base4swapERS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F_toupper github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_toupper
func F_toupper(m *base.Module, l0 int32) int32

//go:linkname F___strftime_l github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___strftime_l
func F___strftime_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji
func F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_
func F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw
func F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32

//go:linkname F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26localeC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC2Ev
func F__ZNSt3__26localeC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212ctype_bynameIwEC2EPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212ctype_bynameIwEC2EPKcm
func F__ZNSt3__212ctype_bynameIwEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__215numpunct_bynameIcE6__initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__215numpunct_bynameIcE6__initEPKc
func F__ZNSt3__215numpunct_bynameIcE6__initEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__222__libcpp_unique_localeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__222__libcpp_unique_localeD2Ev
func F__ZNSt3__222__libcpp_unique_localeD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct
func F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__210__time_getC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__210__time_getC2EPKc
func F__ZNSt3__210__time_getC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE
func F__ZNSt3__218__time_get_storageIcE9__analyzeEcRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE
func F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212ctype_bynameIwED1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212ctype_bynameIwED1Ev
func F__ZNSt3__212ctype_bynameIwED1Ev(m *base.Module, l0 int32) int32

//go:linkname F_my_uncompress github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uncompress
func F_my_uncompress(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item
func F__ZN13Item_str_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Item_str_func8val_realEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Item_str_func8val_realEv
func F__ZN13Item_str_func8val_realEv(m *base.Module, l0 int32) float64

//go:linkname F__ZN17Item_func_replace16val_str_internalEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_func_replace16val_str_internalEP6Stringb
func F__ZN17Item_func_replace16val_str_internalEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def
func F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail18parse_dynamic_specIcEENS1_25parse_dynamic_spec_resultIT_EEPKS4_S7_RiRNS1_7arg_refIS4_EERNS0_13parse_contextIS4_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail18parse_dynamic_specIcEENS1_25parse_dynamic_spec_resultIT_EEPKS4_S7_RiRNS1_7arg_refIS4_EERNS0_13parse_contextIS4_EE
func F__ZN3fmt3v126detail18parse_dynamic_specIcEENS1_25parse_dynamic_spec_resultIT_EEPKS4_S7_RiRNS1_7arg_refIS4_EERNS0_13parse_contextIS4_EE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN3fmt3v1212report_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v1212report_errorEPKc
func F__ZN3fmt3v1212report_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE
func F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_
func F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_
func F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_
func F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_
func F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refE
func F__ZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi
func F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Item_sum14check_sum_funcEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14check_sum_funcEP3THDPP4Item
func F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler
func F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Item_sum_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Item_sum_sumC2EP3THDPS_
func F__ZN12Item_sum_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String9append_wcEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9append_wcEm
func F__ZN6String9append_wcEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Item_char_typecast22fix_length_and_dec_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_char_typecast22fix_length_and_dec_strEv
func F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String
func F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_
func F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE
func F__ZNK6Parser12Postfix_sign3getEPbPN9Tokenizer2LSE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_
func F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_
func F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL21my_xpath_parse_OrExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21my_xpath_parse_OrExprP11my_xpath_st
func F__ZL21my_xpath_parse_OrExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_xml_str_func3XML5parseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Item_xml_str_func3XML5parseEv
func F__ZN17Item_xml_str_func3XML5parseEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_nodeset_funcD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Item_nodeset_funcD2Ev
func F__ZN17Item_nodeset_funcD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL12nodeset2boolP11my_xpath_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL12nodeset2boolP11my_xpath_stP4Item
func F__ZL12nodeset2boolP11my_xpath_stP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st
func F__ZL29my_xpath_parse_RelationalExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_
func F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st
func F__ZL35my_xpath_parse_RelativeLocationPathP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN14Arg_comparator24compare_e_json_str_basicEP4ItemS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Arg_comparator24compare_e_json_str_basicEP4ItemS1_
func F__ZN14Arg_comparator24compare_e_json_str_basicEP4ItemS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Item_func_json_searchD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Item_func_json_searchD2Ev
func F__ZN21Item_func_json_searchD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array
func F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z11key_restorePhPKhP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11key_restorePhPKhP6st_keyj
func F__Z11key_restorePhPKhP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z12field_unpackP6StringP5FieldPKhjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12field_unpackP6StringP5FieldPKhjb
func F__Z12field_unpackP6StringP5FieldPKhjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z11is_key_usedP5TABLEjPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11is_key_usedP5TABLEjPK9st_bitmap
func F__Z11is_key_usedP5TABLEjPK9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7key_cmpP16st_key_part_infoPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7key_cmpP16st_key_part_infoPKhj
func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13get_lock_dataP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13get_lock_dataP3THDPP5TABLEjj
func F__Z13get_lock_dataP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj
func F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Global_read_lock21lock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Global_read_lock21lock_global_read_lockEP3THD
func F__ZN16Global_read_lock21lock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Global_read_lock23unlock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Global_read_lock23unlock_global_read_lockEP3THD
func F__ZN16Global_read_lock23unlock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Global_read_lock34make_global_read_lock_block_commitEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Global_read_lock34make_global_read_lock_block_commitEP3THD
func F__ZN16Global_read_lock34make_global_read_lock_block_commitEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type
func F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9MYSQL_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9MYSQL_LOG5closeEj
func F__ZN9MYSQL_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Query_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Query_log_eventD2Ev
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z13binlog_commitP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13binlog_commitP3THDbb
func F__Z13binlog_commitP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17binlog_cache_data23reset_for_engine_binlogEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17binlog_cache_data23reset_for_engine_binlogEv
func F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m *base.Module, l0 int32)

//go:linkname F__ZN17binlog_cache_data5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17binlog_cache_data5resetEv
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr
func F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr
func F__ZL25binlog_engine_xa_rollbackP3THDP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11event_xid_t9serializeEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11event_xid_t9serializeEPcm
func F__ZN11event_xid_t9serializeEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb
func F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb
func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD
func F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb
func F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG6rotateEbPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG6rotateEbPbb
func F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11open_binlogP11st_io_cachePKcPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11open_binlogP11st_io_cachePKcPS2_
func F__Z11open_binlogP11st_io_cachePKcPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG5closeEj
func F__ZN13MYSQL_BIN_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb
func F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb
func F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv
func F__ZN13MYSQL_BIN_LOG20read_state_from_fileEv(m *base.Module) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob
func F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb
func F__ZN13MYSQL_BIN_LOG7recoverEP11st_log_infoPKcP11st_io_cacheP28Format_description_log_eventb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb
func F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32

//go:linkname F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj
func F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17general_log_printP3THD19enum_server_commandPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17general_log_printP3THD19enum_server_commandPKcz
func F__Z17general_log_printP3THD19enum_server_commandPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17general_log_writeP3THD19enum_server_commandPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17general_log_writeP3THD19enum_server_commandPKcm
func F__Z17general_log_writeP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19get_gtid_list_eventP11st_io_cachePP19Gtid_list_log_event github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19get_gtid_list_eventP11st_io_cachePP19Gtid_list_log_event
func F__Z19get_gtid_list_eventP11st_io_cachePP19Gtid_list_log_event(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data
func F__ZN9Event_log11write_cacheEP3THDP17binlog_cache_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_compress2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_compress2
func F_compress2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_compressBound github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compressBound
func F_compressBound(m *base.Module, l0 int32) int32

//go:linkname F__Z19binlog_buf_compressPKhPhjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19binlog_buf_compressPKhPhjPj
func F__Z19binlog_buf_compressPKhPhjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm
func F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg
func F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN23Annotate_rows_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN23Annotate_rows_log_eventD2Ev
func F__ZN23Annotate_rows_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Log_event_writer10write_dataEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Log_event_writer10write_dataEPKhm
func F__ZN16Log_event_writer10write_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Log_event10write_dataEP16Log_event_writerPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Log_event10write_dataEP16Log_event_writerPKcm
func F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10my_decimalC2EP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10my_decimalC2EP5Field
func F__ZN10my_decimalC2EP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_net_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_net_realloc
func F_net_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_net_write_command github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_net_write_command
func F_net_write_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_net_read_packet github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_net_read_packet
func F_my_net_read_packet(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12my_real_readP6st_netPmc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12my_real_readP6st_netPmc
func F__ZL12my_real_readP6st_netPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7SEL_ARG19increment_use_countEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG19increment_use_countEl
func F__ZN7SEL_ARG19increment_use_countEl(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18QUICK_RANGE_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18QUICK_RANGE_SELECTD2Ev
func F__ZN18QUICK_RANGE_SELECTD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string
func F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Json_writer_object3addEPKcy
func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info
func F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN17Json_writer_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_writer_arrayD2Ev
func F__ZN17Json_writer_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_objectC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_objectC2EP3THDPKc
func F__ZN18Json_writer_objectC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE
func F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int32

//go:linkname F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addIjvEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object3addIjvEERS_PKcT_
func F__ZN18Json_writer_object3addIjvEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_object3addEPKcP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcP4Item
func F__ZN18Json_writer_object3addEPKcP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22store_key_image_to_recP5FieldPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22store_key_image_to_recP5FieldPhj
func F__Z22store_key_image_to_recP5FieldPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item
func F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item
func F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM
func F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item
func F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item
func F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item
func F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv
func F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_func_betweenD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_func_betweenD2Ev
func F__ZN17Item_func_betweenD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_object3addIxvEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Json_writer_object3addIxvEERS_PKcT_
func F__ZN18Json_writer_object3addIxvEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z27sql_restore_definition_filePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27sql_restore_definition_filePK25st_mysql_const_lex_string
func F__Z27sql_restore_definition_filePK25st_mysql_const_lex_string(m *base.Module, l0 int32)

//go:linkname F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook
func F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Protocol13end_statementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol13end_statementEv
func F__ZN8Protocol13end_statementEv(m *base.Module, l0 int32)

//go:linkname F__ZL15rr_handle_errorP11READ_RECORDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15rr_handle_errorP11READ_RECORDi
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__ZN10Rpl_filterD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Rpl_filterD2Ev
func F__ZN10Rpl_filterD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN15Gis_read_stream15get_next_numberEPd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15Gis_read_stream15get_next_numberEPd
func F__ZN15Gis_read_stream15get_next_numberEPd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Gis_read_stream13set_error_msgEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15Gis_read_stream13set_error_msgEPKc
func F__ZN15Gis_read_stream13set_error_msgEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry6as_wktEP6StringPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Geometry6as_wktEP6StringPPKc
func F__ZN8Geometry6as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String
func F__ZN8Geometry16create_from_jsonEP15Geometry_bufferP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String
func F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Gis_polygon14init_from_jsonEP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Gis_polygon14init_from_jsonEP16st_json_engine_tbP6String
func F__ZN11Gis_polygon14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE
func F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15start_new_transD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15start_new_transD2Ev
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL10sp_compileP3THDP6StringyP10sp_packageP27Stored_program_creation_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10sp_compileP3THDP6StringyP10sp_packageP27Stored_program_creation_ctx
func F__ZL10sp_compileP3THDP6StringyP10sp_packageP27Stored_program_creation_ctx(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZN12Item_splocal20append_value_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_splocal20append_value_for_logEP3THDP6String
func F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD16sp_fix_func_itemEPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD16sp_fix_func_itemEPP4Item
func F__ZN3THD16sp_fix_func_itemEPP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item
func F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type
func F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head12set_stmt_endEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head12set_stmt_endEP3THDPKc
func F__ZN7sp_head12set_stmt_endEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE
func F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local
func F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head9reset_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head9reset_lexEP3THD
func F__ZN7sp_head9reset_lexEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head21check_unresolved_gotoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head21check_unresolved_gotoEv
func F__ZN7sp_head21check_unresolved_gotoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct
func F__ZN7sp_head9add_instrEP27sp_instr_cursor_copy_struct(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head8optimizeEv
func F__ZN7sp_head8optimizeEv(m *base.Module, l0 int32)

//go:linkname F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex
func F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv
func F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj
func F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref
func F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition
func F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_rcontext13set_case_exprEP3THDiPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontext13set_case_exprEP3THDiPP4Item
func F__ZN11sp_rcontext13set_case_exprEP3THDiPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi
func F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE
func F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Locked_tables_list13reopen_tablesEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list13reopen_tablesEP3THDb
func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function
func F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12flush_tablesP3THD17flush_tables_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12flush_tablesP3THD17flush_tables_type
func F__Z12flush_tablesP3THD17flush_tables_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14is_locked_viewP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14is_locked_viewP3THDP10TABLE_LIST
func F__Z14is_locked_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD
func F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Open_table_context24recover_from_failed_openEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Open_table_context24recover_from_failed_openEv
func F__ZN18Open_table_context24recover_from_failed_openEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm
func F__ZL26upgrade_lock_if_not_existsP3THDRK14DDL_options_stP10TABLE_LISTm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST
func F__ZL25check_lock_and_start_stmtP3THDP17Query_tables_listP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy
func F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb
func F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb
func F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL32not_null_fields_have_null_valuesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL32not_null_fields_have_null_valuesP5TABLE
func F__ZL32not_null_fields_have_null_valuesP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb
func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28dynamic_column_error_message23enum_dyncol_func_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dynamic_column_error_message23enum_dyncol_func_result
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache16lock_and_suspendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache16lock_and_suspendEv
func F__ZN11Query_cache16lock_and_suspendEv(m *base.Module)

//go:linkname F__ZN11Query_cache4lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache4lockEP3THD
func F__ZN11Query_cache4lockEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache5abortEP3THDP15Query_cache_tls github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Query_cache5abortEP3THDP15Query_cache_tls
func F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache13end_of_resultEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache13end_of_resultEP3THD
func F__ZN11Query_cache13end_of_resultEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache6resizeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache6resizeEm
func F__ZN11Query_cache6resizeEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Query_cache21send_result_to_clientEP3THDPcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache21send_result_to_clientEP3THDPcj
func F__ZN11Query_cache21send_result_to_clientEP3THDPcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache5flushEv
func F__ZN11Query_cache5flushEv(m *base.Module)

//go:linkname F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc
func F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_subselect7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Item_in_subselect7cleanupEv
func F__ZN17Item_in_subselect7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN
func F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK13Key_part_spec18check_key_for_blobEPK7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK13Key_part_spec18check_key_for_blobEPK7handler
func F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK13Key_part_spec25check_key_length_for_blobEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK13Key_part_spec25check_key_length_for_blobEv
func F__ZNK13Key_part_spec25check_key_length_for_blobEv(m *base.Module, l0 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD14awake_no_mutexE12killed_stateiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD14awake_no_mutexE12killed_stateiPKc
func F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THDC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THDC2Eybb
func F__ZN3THDC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm
func F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thd_calloc
func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_strmake
func F_thd_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX
func F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD16init_for_queriesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD16init_for_queriesEv
func F__ZN3THD16init_for_queriesEv(m *base.Module, l0 int32)

//go:linkname F__Z13add_to_statusP17system_status_varS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13add_to_statusP17system_status_varS0_
func F__Z13add_to_statusP17system_status_varS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD6set_dbEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD6set_dbEPK25st_mysql_const_lex_string
func F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD19cleanup_after_queryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD19cleanup_after_queryEv
func F__ZN3THD19cleanup_after_queryEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena10free_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_arena10free_itemsEv
func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_
func F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm
func F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t
func F__ZN3THD19make_string_literalEPKcm17enum_repertoire_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD21give_protection_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD21give_protection_errorEv
func F__ZN3THD21give_protection_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD17add_changed_tableEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD17add_changed_tableEPKcm
func F__ZN3THD17add_changed_tableEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD19push_final_warningsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD19push_final_warningsEv
func F__ZN3THD19push_final_warningsEv(m *base.Module, l0 int32)

//go:linkname F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache
func F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Query_arena15set_query_arenaEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_arena15set_query_arenaEPS_
func F__ZN11Query_arena15set_query_arenaEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext
func F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17thd_send_progressP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17thd_send_progressP3THD
func F__ZL17thd_send_progressP3THD(m *base.Module, l0 int32)

//go:linkname F__Z22destroy_background_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22destroy_background_thdP3THD
func F__Z22destroy_background_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__Z9reset_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9reset_thdP3THD
func F__Z9reset_thdP3THD(m *base.Module, l0 int32)

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_thd_wait_end
func F_thd_wait_end(m *base.Module, l0 int32)

//go:linkname F__ZN3THD41commit_whole_transaction_and_close_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD41commit_whole_transaction_and_close_tablesEv
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15start_new_transC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15start_new_transC2EP3THD
func F__ZN15start_new_transC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD21decide_logging_formatEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD21decide_logging_formatEP10TABLE_LIST
func F__ZN3THD21decide_logging_formatEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN23Discrete_intervals_list6appendEyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23Discrete_intervals_list6appendEyyy
func F__ZN23Discrete_intervals_list6appendEyyy(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)

//go:linkname F__ZN6AUTHID4copyEP11st_mem_rootPK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6AUTHID4copyEP11st_mem_rootPK25st_mysql_const_lex_stringS4_
func F__ZN6AUTHID4copyEP11st_mem_rootPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t
func F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3THD44charset_collation_context_create_table_in_dbEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD44charset_collation_context_create_table_in_dbEPKc
func F__ZN3THD44charset_collation_context_create_table_in_dbEPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc
func F__ZNK21Charset_loader_server29raise_unknown_collation_errorEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8cdestroyP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8cdestroyP18Server_side_cursor
func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32)

//go:linkname F__Z11load_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11load_db_optP3THDPKcP23Schema_specification_st
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b
func F__Z21drop_database_objectsP3THDPK25st_mysql_const_lex_stringS3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16rm_dir_w_symlinkPKcc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16rm_dir_w_symlinkPKcc
func F__Z16rm_dir_w_symlinkPKcc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22check_db_dir_existencePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22check_db_dir_existencePKc
func F__Z22check_db_dir_existencePKc(m *base.Module, l0 int32) int32

//go:linkname F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb
func F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5TABLE10delete_rowILb0EEEib github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE10delete_rowILb0EEEib
func F__ZN5TABLE10delete_rowILb0EEEib(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj
func F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27transform_condition_or_partP3THDP4ItemMS1_FS2_S0_PhES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27transform_condition_or_partP3THDP4ItemMS1_FS2_S0_PhES3_
func F__Z27transform_condition_or_partP3THDP4ItemMS1_FS2_S0_PhES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm
func F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21mysql_ha_flush_tablesP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21mysql_ha_flush_tablesP3THDP10TABLE_LIST
func F__Z21mysql_ha_flush_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24check_view_single_updateR4ListI4ItemEPS1_P10TABLE_LISTPyb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL24check_view_single_updateR4ListI4ItemEPS1_P10TABLE_LISTPyb
func F__ZL24check_view_single_updateR4ListI4ItemEPS1_P10TABLE_LISTPyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23vers_insert_history_rowP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23vers_insert_history_rowP5TABLE
func F__Z23vers_insert_history_rowP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string
func F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_
func F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX16main_select_pushEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16main_select_pushEb
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEXC2Ev
func F__ZN3LEXC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX5startEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX5startEP3THD
func F__ZN3LEX5startEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26sp_create_assignment_instrP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26sp_create_assignment_instrP3THDbb
func F__Z26sp_create_assignment_instrP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit14set_nest_levelEi
func F__ZN18st_select_lex_unit14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex16check_parametersEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex16check_parametersEPS_
func F__ZN13st_select_lex16check_parametersEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX
func F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX
func F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z7lex_endP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z7lex_endP3LEX
func F__Z7lex_endP3LEX(m *base.Module, l0 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN18st_select_lex_unit22cleanup_stranded_unitsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit22cleanup_stranded_unitsEv
func F__ZN18st_select_lex_unit22cleanup_stranded_unitsEv(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE
func F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX10alloc_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX10alloc_unitEv
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX12alloc_selectEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX12alloc_selectEb
func F__ZN3LEX12alloc_selectEb(m *base.Module, l0 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string
func F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb
func F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX16sp_continue_loopEP3THDP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX16sp_continue_loopEP3THDP8sp_label
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX16sp_continue_loopEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX16sp_continue_loopEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_
func F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item
func F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex30build_cond_for_grouping_fieldsEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex30build_cond_for_grouping_fieldsEP3THDP4Itemb
func F__ZN13st_select_lex30build_cond_for_grouping_fieldsEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE
func F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb
func F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_
func F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9free_listP6I_ListI8i_stringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9free_listP6I_ListI8i_stringE
func F__Z9free_listP6I_ListI8i_stringE(m *base.Module, l0 int32)

//go:linkname F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_
func F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z15is_update_query16enum_sql_command github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15is_update_query16enum_sql_command
func F__Z15is_update_query16enum_sql_command(m *base.Module, l0 int32) int32

//go:linkname F__Z11alloc_queryP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11alloc_queryP3THDPKcm
func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type
func F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z13cleanup_itemsP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13cleanup_itemsP4Item
func F__Z13cleanup_itemsP4Item(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD
func F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb
func F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb
func F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST
func F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb
func F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z16get_part_for_bufPKhS0_P14partition_infoPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16get_part_for_bufPKhS0_P14partition_infoPj
func F__Z16get_part_for_bufPKhS0_P14partition_infoPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18set_up_field_arrayP3THDP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18set_up_field_arrayP3THDP5TABLEb
func F__ZL18set_up_field_arrayP3THDP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_
func F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z35get_partition_id_range_for_endpointP14partition_infobb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z35get_partition_id_range_for_endpointP14partition_infobb
func F__Z35get_partition_id_range_for_endpointP14partition_infobb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17set_key_field_ptrP6st_keyPKhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17set_key_field_ptrP6st_keyPKhS2_
func F__Z17set_key_field_ptrP6st_keyPKhS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z21create_partition_namePcmPKcS1_jb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_partition_namePcmPKcS1_jb
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j
func F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi
func F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL12reap_pluginsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL12reap_pluginsv
func F__ZL12reap_pluginsv(m *base.Module)

//go:linkname F__ZL19plugin_deinitializeP13st_plugin_intb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19plugin_deinitializeP13st_plugin_intb
func F__ZL19plugin_deinitializeP13st_plugin_intb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL10plugin_delP13st_plugin_intj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10plugin_delP13st_plugin_intj
func F__ZL10plugin_delP13st_plugin_intj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17cleanup_variablesP16system_variables github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL17cleanup_variablesP16system_variables
func F__ZL17cleanup_variablesP16system_variables(m *base.Module, l0 int32)

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12find_sys_varP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12find_sys_varP3THDPKcmbb
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19execute_server_codeP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL19execute_server_codeP3THDPKcm
func F__ZL19execute_server_codeP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN6reinitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN6reinitEv
func F__ZN4JOIN6reinitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb
func F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM
func F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32

//go:linkname F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb
func F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11choose_planP4JOINyP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11choose_planP4JOINyP10TABLE_LIST
func F__Z11choose_planP4JOINyP10TABLE_LIST(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object14add_table_nameEPK13st_join_table
func F__ZN18Json_writer_object14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19make_cond_after_sjmP3THDP4ItemS2_yyb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL19make_cond_after_sjmP3THDP4ItemS2_yyb
func F__ZL19make_cond_after_sjmP3THDP4ItemS2_yyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32

//go:linkname F__ZL25add_found_match_trig_condP3THDP13st_join_tableP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25add_found_match_trig_condP3THDP13st_join_tableP4ItemS2_
func F__ZL25add_found_match_trig_condP3THDP13st_join_tableP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_
func F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__Z21join_init_read_recordP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21join_init_read_recordP13st_join_table
func F__Z21join_init_read_recordP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN17get_examined_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN17get_examined_rowsEv
func F__ZN4JOIN17get_examined_rowsEv(m *base.Module, l0 int32) float64

//go:linkname F__ZL18revise_cache_usageP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18revise_cache_usageP13st_join_table
func F__ZL18revise_cache_usageP13st_join_table(m *base.Module, l0 int32)

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN4execEv
func F__ZN4JOIN4execEv(m *base.Module, l0 int32) int32

//go:linkname F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_
func F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32)

//go:linkname F__ZN10TABLE_LIST13is_active_sjmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_active_sjmEv
func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler16ha_write_tmp_rowEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler16ha_write_tmp_rowEPh
func F__ZN7handler16ha_write_tmp_rowEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14open_tmp_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_tmp_tableP5TABLE
func F__Z14open_tmp_tableP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZL38test_if_equality_guarantees_uniquenessP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL38test_if_equality_guarantees_uniquenessP4ItemS0_
func F__ZL38test_if_equality_guarantees_uniquenessP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL
func F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param
func F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_
func F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__Z10copy_funcsPP4ItemPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10copy_funcsPP4ItemPK3THD
func F__Z10copy_funcsPP4ItemPK3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_
func F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z14servers_reloadP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14servers_reloadP3THD
func F__Z14servers_reloadP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST
func F__Z27uses_only_table_name_fieldsP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19create_schema_tableP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19create_schema_tableP3THDP10TABLE_LIST
func F__Z19create_schema_tableP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb
func F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_
func F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN13Binary_string11realloc_rawEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string11realloc_rawEm
func F__ZN13Binary_string11realloc_rawEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String7set_intExbPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String7set_intExbPK15charset_info_st
func F__ZN6String7set_intExbPK15charset_info_st(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7set_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string7set_hexEPKcj
func F__ZN13Binary_string7set_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type
func F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13Binary_string4copyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string4copyEv
func F__ZN13Binary_string4copyEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Binary_string4copyERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Binary_string4copyERKS_
func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string4copyEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Binary_string4copyEPKcm
func F__ZN13Binary_string4copyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string18realloc_with_extraEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string18realloc_with_extraEm
func F__ZN13Binary_string18realloc_with_extraEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String23append_for_single_quoteEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String23append_for_single_quoteEPKcm
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String15append_semi_hexEPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6String15append_semi_hexEPKcjPK15charset_info_st
func F__ZN6String15append_semi_hexEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb
func F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28write_bin_log_with_if_existsP3THDbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28write_bin_log_with_if_existsP3THDbbbb
func F__Z28write_bin_log_with_if_existsP3THDbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc
func F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN17Column_definition19prepare_stage2_blobEP7handleryj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Column_definition19prepare_stage2_blobEP7handleryj
func F__ZN17Column_definition19prepare_stage2_blobEP7handleryj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE
func F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m *base.Module, l0 int32)

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string
func F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb
func F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL31ddl_log_increment_phase_no_lockj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL31ddl_log_increment_phase_no_lockj
func F__ZL31ddl_log_increment_phase_no_lockj(m *base.Module, l0 int32) int32

//go:linkname F__ZL18read_ddl_log_entryjP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL18read_ddl_log_entryjP16st_ddl_log_entry
func F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15rename_triggersP3THDP16st_ddl_log_entryb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15rename_triggersP3THDP16st_ddl_log_entryb
func F__ZL15rename_triggersP3THDP16st_ddl_log_entryb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_
func F__ZL20execute_rename_tableP3THDP16st_ddl_log_entryP7handlerPK25st_mysql_const_lex_stringS7_S7_S7_jPcS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc
func F__ZL18execute_drop_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String
func F__ZL26ddl_log_drop_to_binary_logP3THDP16st_ddl_log_entryP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12update_phasejh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12update_phasejh
func F__ZL12update_phasejh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16ddl_log_completeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ddl_log_completeP16st_ddl_log_state
func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z20ddl_log_update_phaseP16st_ddl_log_stateh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20ddl_log_update_phaseP16st_ddl_log_stateh
func F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18ddl_log_update_xidP16st_ddl_log_statey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18ddl_log_update_xidP16st_ddl_log_statey
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry
func F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_
func F__Z18ddl_log_drop_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_
func F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18ddl_log_delete_frmP16st_ddl_log_statePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18ddl_log_delete_frmP16st_ddl_log_statePKc
func F__Z18ddl_log_delete_frmP16st_ddl_log_statePKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m
func F__ZN19Table_triggers_list17drop_all_triggersEP3THDPK25st_mysql_const_lex_stringS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE
func F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13st_select_lex7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex7cleanupEv
func F__ZN13st_select_lex7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit13delete_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11select_unit13delete_recordEv
func F__ZN11select_unit13delete_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__Z14compare_recordPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14compare_recordPK5TABLE
func F__Z14compare_recordPK5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZL32prepare_record_for_error_messageiP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL32prepare_record_for_error_messageiP5TABLE
func F__ZL32prepare_record_for_error_messageiP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17check_key_in_viewP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17check_key_in_viewP3THDP10TABLE_LIST
func F__Z17check_key_in_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_
func F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN27Gcalc_operation_transporter9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN27Gcalc_operation_transporter9add_pointEdd
func F__ZN27Gcalc_operation_transporter9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN21Gcalc_result_receiver14complete_shapeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Gcalc_result_receiver14complete_shapeEv
func F__ZN21Gcalc_result_receiver14complete_shapeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN23Gcalc_operation_reducer15connect_threadsEiiPNS_13active_threadES1_PKN19Gcalc_scan_iterator5pointES5_S1_PKS2_N14Gcalc_function10shape_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23Gcalc_operation_reducer15connect_threadsEiiPNS_13active_threadES1_PKN19Gcalc_scan_iterator5pointES5_S1_PKS2_N14Gcalc_function10shape_typeE
func F__ZN23Gcalc_operation_reducer15connect_threadsEiiPNS_13active_threadES1_PKN19Gcalc_scan_iterator5pointES5_S1_PKS2_N14Gcalc_function10shape_typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN23Gcalc_operation_reducer17get_result_threadEPNS_9res_pointEP21Gcalc_result_receiveriS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN23Gcalc_operation_reducer17get_result_threadEPNS_9res_pointEP21Gcalc_result_receiveriS1_
func F__ZN23Gcalc_operation_reducer17get_result_threadEPNS_9res_pointEP21Gcalc_result_receiveriS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Gcalc_dyn_list13alloc_new_blkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14Gcalc_dyn_list13alloc_new_blkEv
func F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listD2Ev
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z16gcalc_mul_coord1PjPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16gcalc_mul_coord1PjPKjS1_
func F__Z16gcalc_mul_coord1PjPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19Gcalc_scan_iterator4stepEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Gcalc_scan_iterator4stepEv
func F__ZN19Gcalc_scan_iterator4stepEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st
func F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc
func F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZL25change_to_partiton_enginePP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL25change_to_partiton_enginePP13st_plugin_int
func F__ZL25change_to_partiton_enginePP13st_plugin_int(m *base.Module, l0 int32) int32

//go:linkname F__ZL16create_key_infosP3THDPKhS2_jP6st_keyjPjP11TABLE_SHAREjS4_P19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16create_key_infosP3THDPKhS2_jP6st_keyjPjP11TABLE_SHAREjS4_P19st_mysql_lex_string
func F__ZL16create_key_infosP3THDPKhS2_jP6st_keyjPjP11TABLE_SHAREjS4_P19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh
func F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16append_unescapedP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16append_unescapedP6StringPKcmb
func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST13cleanup_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10TABLE_LIST13cleanup_itemsEv
func F__ZN10TABLE_LIST13cleanup_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST17view_check_optionEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17view_check_optionEP3THDb
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string
func F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb
func F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap
func F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST19process_index_hintsEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST19process_index_hintsEP5TABLE
func F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE23update_generated_fieldsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE23update_generated_fieldsEv
func F__ZN5TABLE23update_generated_fieldsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE24vers_update_fields_vcolsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE24vers_update_fields_vcolsEv
func F__ZN5TABLE24vers_update_fields_vcolsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE32evaluate_update_default_functionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE32evaluate_update_default_functionEv
func F__ZN5TABLE32evaluate_update_default_functionEv(m *base.Module, l0 int32)

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj
func F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10my_tz_freev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10my_tz_freev
func F__Z10my_tz_freev(m *base.Module)

//go:linkname F__ZN6UniqueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6UniqueD2Ev
func F__ZN6UniqueD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_
func F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_XXH3_64bits_withSeed github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_XXH3_64bits_withSeed
func F_XXH3_64bits_withSeed(m *base.Module, l0 int32, l1 int32, l2 int64) int64

//go:linkname F_XXH3_64bits_digest github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_XXH3_64bits_digest
func F_XXH3_64bits_digest(m *base.Module, l0 int32) int64

//go:linkname F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE
func F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Alter_infoC2ERKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Alter_infoC2ERKS_P11st_mem_root
func F__ZN10Alter_infoC2ERKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24default_regex_flags_pcreP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24default_regex_flags_pcreP3THD
func F__Z24default_regex_flags_pcreP3THD(m *base.Module, l0 int32) int32

//go:linkname F_perror github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_perror
func F_perror(m *base.Module)

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18ut_print_timestampP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ut_print_timestampP8_IO_FILE
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32)

//go:linkname F__Z11ut_get_namePK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11ut_get_namePK5trx_tPKc
func F__Z11ut_get_namePK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE
func F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsE7dberr_t
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib4infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN2ib4infoD2Ev
func F__ZN2ib4infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib4warnD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib4warnD2Ev
func F__ZN2ib4warnD2Ev(m *base.Module, l0 int32) int32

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

//go:linkname F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_
func F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv
func F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10rbt_createmPFiPKvS0_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10rbt_createmPFiPKvS0_E
func F__Z10rbt_createmPFiPKvS0_E(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t
func F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E
func F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_tpool_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_tpool_wait_end
func F_tpool_wait_end(m *base.Module)

//go:linkname F__ZN5tpool10task_groupD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool10task_groupD2Ev
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv
func F__ZN5tpool19thread_pool_generic13timer_generic6disarmEv(m *base.Module, l0 int32)

//go:linkname F__Z16ib_vector_createP10ib_alloc_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ib_vector_createP10ib_alloc_tmm
func F__Z16ib_vector_createP10ib_alloc_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv
func F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN14srw_mutex_implILb1EE4wakeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14srw_mutex_implILb1EE4wakeEv
func F__ZN14srw_mutex_implILb1EE4wakeEv(m *base.Module, l0 int32)

//go:linkname F__ZN14srw_mutex_implILb1EE13wait_and_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14srw_mutex_implILb1EE13wait_and_lockEv
func F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m *base.Module, l0 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE7wr_waitEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14ssux_lock_implILb1EE7wr_waitEj
func F__ZN14ssux_lock_implILb1EE7wr_waitEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv
func F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m *base.Module, l0 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv
func F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7rd_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9srw_lock_ILb1EE7rd_waitEv
func F__ZN9srw_lock_ILb1EE7rd_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9srw_lock_ILb1EE7wr_waitEv
func F__ZN9srw_lock_ILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z19buf_calc_page_crc32PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19buf_calc_page_crc32PKh
func F__Z19buf_calc_page_crc32PKh(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Datafile5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile5closeEv
func F__ZN8Datafile5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile19validate_first_pageEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Datafile19validate_first_pageEPKh
func F__ZN8Datafile19validate_first_pageEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb(m *base.Module) int32

//go:linkname F__ZN14RemoteDatafile16create_link_fileEN3st_4spanIKcEEPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14RemoteDatafile16create_link_fileEN3st_4spanIKcEEPS2_
func F__ZN14RemoteDatafile16create_link_fileEN3st_4spanIKcEEPS2_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE
func F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32)

//go:linkname F__ZN10Tablespace8shutdownEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Tablespace8shutdownEv
func F__ZN10Tablespace8shutdownEv(m *base.Module, l0 int32)

//go:linkname F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t
func F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z23eval_node_alloc_val_bufPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23eval_node_alloc_val_bufPvm
func F__Z23eval_node_alloc_val_bufPvm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9eval_funcP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9eval_funcP11func_node_t
func F__Z9eval_funcP11func_node_t(m *base.Module, l0 int32)

//go:linkname F__Z19sym_tab_add_int_litP9sym_tab_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19sym_tab_add_int_litP9sym_tab_tm
func F__Z19sym_tab_add_int_litP9sym_tab_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19sym_tab_add_str_litP9sym_tab_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19sym_tab_add_str_litP9sym_tab_tPKhm
func F__Z19sym_tab_add_str_litP9sym_tab_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18sym_tab_rebind_litP10sym_node_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18sym_tab_rebind_litP10sym_node_tPKvm
func F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z14sym_tab_add_idP9sym_tab_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14sym_tab_add_idP9sym_tab_tPhm
func F__Z14sym_tab_add_idP9sym_tab_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm
func F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD
func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL22buf_read_release_countP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL22buf_read_release_countP11buf_block_tm
func F__ZL22buf_read_release_countP11buf_block_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12dtuple_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dtuple_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPK8dtuple_t
func F__Z12dtuple_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPK8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t
func F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t
func F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z15log_decrypt_mtrPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15log_decrypt_mtrPhPKh
func F__Z15log_decrypt_mtrPhPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9log_crypt6finishEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9log_crypt6finishEv
func F__ZN9log_crypt6finishEv(m *base.Module, l0 int32)

//go:linkname F_posix_fadvise github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_posix_fadvise
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16srv_mon_get_info12monitor_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16srv_mon_get_info12monitor_id_t
func F__Z16srv_mon_get_info12monitor_id_t(m *base.Module, l0 int32) int32

//go:linkname F__Z16srv_mon_get_name12monitor_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16srv_mon_get_name12monitor_id_t
func F__Z16srv_mon_get_name12monitor_id_t(m *base.Module, l0 int32) int32

//go:linkname F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t
func F__Z26srv_mon_set_module_control12monitor_id_t12mon_option_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t
func F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj
func F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fgetc
func F_fgetc(m *base.Module, l0 int32) int32

//go:linkname F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_
func F__ZL18decrypt_decompressP17fil_space_crypt_tjN3st_4spanIhEEjPhS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN6detail10scope_exitIZL23handle_instant_metadataP12dict_table_tRK10row_importE3_x24_3ED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6detail10scope_exitIZL23handle_instant_metadataP12dict_table_tRK10row_importE3_x24_3ED2Ev
func F__ZN6detail10scope_exitIZL23handle_instant_metadataP12dict_table_tRK10row_importE3_x24_3ED2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE
func F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28row_mysql_store_true_var_lenPhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28row_mysql_store_true_var_lenPhmm
func F__Z28row_mysql_store_true_var_lenPhmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17row_mysql_pad_colmPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17row_mysql_pad_colmPhm
func F__Z17row_mysql_pad_colmPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t
func F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t
func F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj
func F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t
func F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12row_ins_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12row_ins_stepP9que_thr_t
func F__Z12row_ins_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t
func F__Z20dict_drop_index_treeP10btr_pcur_tP5trx_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t
func F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE
func F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZL34row_purge_remove_clust_if_poss_lowP12purge_node_t14btr_latch_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL34row_purge_remove_clust_if_poss_lowP12purge_node_t14btr_latch_mode
func F__ZL34row_purge_remove_clust_if_poss_lowP12purge_node_t14btr_latch_mode(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t
func F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24row_purge_del_mark_errorRK9btr_cur_tRK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24row_purge_del_mark_errorRK9btr_cur_tRK8dtuple_t
func F__ZL24row_purge_del_mark_errorRK9btr_cur_tRK8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13row_undo_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13row_undo_stepP9que_thr_t
func F__Z13row_undo_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN5trx_t12rollback_lowEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t12rollback_lowEPKy
func F__ZN5trx_t12rollback_lowEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_rollback_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22trx_rollback_for_mysqlP5trx_t
func F__Z22trx_rollback_for_mysqlP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t
func F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t
func F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22fts_optimize_add_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22fts_optimize_add_tableP12dict_table_t
func F__Z22fts_optimize_add_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z16fts_cache_createP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16fts_cache_createP12dict_table_t
func F__Z16fts_cache_createP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t
func F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t
func F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z15fts_drop_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15fts_drop_tablesP5trx_tRK12dict_table_t
func F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm
func F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14fts_init_indexP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14fts_init_indexP12dict_table_tb
func F__Z14fts_init_indexP12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18fts_doc_ids_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18fts_doc_ids_createv
func F__Z18fts_doc_ids_createv(m *base.Module) int32

//go:linkname F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm
func F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_
func F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st
func F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5fts_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5fts_tD2Ev
func F__ZN5fts_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z10fts_createP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10fts_createP12dict_table_t
func F__Z10fts_createP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv
func F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m *base.Module, l0 int32)

//go:linkname F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv
func F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t
func F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19row_merge_buf_emptyP15row_merge_buf_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19row_merge_buf_emptyP15row_merge_buf_t
func F__Z19row_merge_buf_emptyP15row_merge_buf_t(m *base.Module, l0 int32) int32

//go:linkname F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t
func F__Z18row_merge_buf_sortP15row_merge_buf_tP15row_merge_dup_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t
func F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm
func F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m
func F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t
func F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 float64, l8 int32) int32

//go:linkname F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_
func F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL25row_merge_drop_index_dictP5trx_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25row_merge_drop_index_dictP5trx_ty
func F__ZL25row_merge_drop_index_dictP5trx_ty(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZL26row_merge_file_create_modePKci github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26row_merge_file_create_modePKci
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32

//go:linkname F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t
func F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m *base.Module, l0 int32)

//go:linkname F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t
func F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5trx_t21bulk_insert_apply_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5trx_t21bulk_insert_apply_lowEv
func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL30mach_read_next_much_compressedPPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30mach_read_next_much_compressedPPKh
func F__ZL30mach_read_next_much_compressedPPKh(m *base.Module, l0 int32) int64

//go:linkname F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t
func F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t
func F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z22trx_undo_report_renameP5trx_tPK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22trx_undo_report_renameP5trx_tPK12dict_table_t
func F__Z22trx_undo_report_renameP5trx_tPK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy
func F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t
func F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t
func F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t
func F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t
func F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t
func F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32

//go:linkname F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t
func F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t
func F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op
func F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t
func F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm
func F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12row_upd_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12row_upd_stepP9que_thr_t
func F__Z12row_upd_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL16yy_create_bufferP8_IO_FILEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL16yy_create_bufferP8_IO_FILEi
func F__ZL16yy_create_bufferP8_IO_FILEi(m *base.Module, l0 int32) int32

//go:linkname F__ZL13string_appendPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13string_appendPKcm
func F__ZL13string_appendPKcm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14yy_fatal_errorPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14yy_fatal_errorPKc
func F__ZL14yy_fatal_errorPKc(m *base.Module, l0 int32)

//go:linkname F__Z9pars_funcPvS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9pars_funcPvS_
func F__Z9pars_funcPvS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z7pars_opiPvS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z7pars_opiPvS_
func F__Z7pars_opiPvS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16pars_select_listPvP10sym_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16pars_select_listPvP10sym_node_t
func F__Z16pars_select_listPvP10sym_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t
func F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27pars_update_statement_startmP10sym_node_tP17col_assign_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27pars_update_statement_startmP10sym_node_tP17col_assign_node_t
func F__Z27pars_update_statement_startmP10sym_node_tP17col_assign_node_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21pars_update_statementP10upd_node_tP10sym_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21pars_update_statementP10upd_node_tP10sym_node_tPv
func F__Z21pars_update_statementP10upd_node_tP10sym_node_tPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23pars_retrieve_table_defP10sym_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL23pars_retrieve_table_defP10sym_node_t
func F__ZL23pars_retrieve_table_defP10sym_node_t(m *base.Module, l0 int32)

//go:linkname F__ZL20pars_set_dfield_typeP8dfield_tP15pars_res_word_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20pars_set_dfield_typeP8dfield_tP15pars_res_word_tmb
func F__ZL20pars_set_dfield_typeP8dfield_tP15pars_res_word_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z20pars_fetch_statementP10sym_node_tS0_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20pars_fetch_statementP10sym_node_tS0_S0_
func F__Z20pars_fetch_statementP10sym_node_tS0_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19pars_open_statementmP10sym_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19pars_open_statementmP10sym_node_t
func F__Z19pars_open_statementmP10sym_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z7yyerrorPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z7yyerrorPKc
func F__Z7yyerrorPKc(m *base.Module)

//go:linkname F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26pars_info_add_int4_literalP11pars_info_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26pars_info_add_int4_literalP11pars_info_tPKcm
func F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25pars_info_add_ull_literalP11pars_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25pars_info_add_ull_literalP11pars_info_tPKcy
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z35dict_stats_persistent_storage_checkb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z35dict_stats_persistent_storage_checkb
func F__Z35dict_stats_persistent_storage_checkb(m *base.Module) int32

//go:linkname F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm
func F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27dict_stats_update_transientP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27dict_stats_update_transientP5trx_tP12dict_table_t
func F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t
func F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t
func F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t
func F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy
func F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase
func F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase(m *base.Module)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb
func F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info
func F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t
func F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z15sel_node_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15sel_node_createP16mem_block_info_t
func F__Z15sel_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z12row_sel_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12row_sel_stepP9que_thr_t
func F__Z12row_sel_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN11purge_sys_t10view_guardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11purge_sys_t10view_guardD2Ev
func F__ZN11purge_sys_t10view_guardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15que_fork_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15que_fork_createP16mem_block_info_t
func F__Z15que_fork_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t
func F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11purge_sys_t8iterator12free_historyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11purge_sys_t8iterator12free_historyEv
func F__ZNK11purge_sys_t8iterator12free_historyEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z19trx_rseg_array_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19trx_rseg_array_initv
func F__Z19trx_rseg_array_initv(m *base.Module) int32

//go:linkname F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty
func F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t10mutex_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t10mutex_lockEv
func F__ZN5trx_t10mutex_lockEv(m *base.Module, l0 int32)

//go:linkname F__Z9lock_waitP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z9lock_waitP9que_thr_t
func F__Z9lock_waitP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t
func F__ZN10lock_sys_t6cancelILb0EEE7dberr_tP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10lock_sys_t14deadlock_checkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10lock_sys_t14deadlock_checkEv
func F__ZN10lock_sys_t14deadlock_checkEv(m *base.Module)

//go:linkname F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE
func F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t
func F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10lock_sys_t7wr_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10lock_sys_t7wr_lockEv
func F__ZN10lock_sys_t7wr_lockEv(m *base.Module)

//go:linkname F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t
func F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25lock_unlock_table_autoincP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25lock_unlock_table_autoincP5trx_t
func F__Z25lock_unlock_table_autoincP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z21dict_mem_index_createP12dict_table_tPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21dict_mem_index_createP12dict_table_tPKcmm
func F__Z21dict_mem_index_createP12dict_table_tPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z19dict_mem_index_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19dict_mem_index_freeP12dict_index_t
func F__Z19dict_mem_index_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t19deserialise_columnsEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_table_t19deserialise_columnsEPKhm
func F__ZN12dict_table_t19deserialise_columnsEPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7btr_sea5allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7btr_sea5allocEm
func F__ZN7btr_sea5allocEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN7btr_sea6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7btr_sea6unlockEv
func F__ZN7btr_sea6unlockEv(m *base.Module)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t
func F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17btr_write_autoincP5trx_tP12dict_index_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17btr_write_autoincP5trx_tP12dict_index_tyb
func F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t
func F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15fsp_header_initP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fsp_header_initP11fil_space_tjP5mtr_t
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t
func F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11buf_dblwr_t21flush_buffered_writesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11buf_dblwr_t21flush_buffered_writesEv
func F__ZN11buf_dblwr_t21flush_buffered_writesEv(m *base.Module)

//go:linkname F__Z27fil_space_create_crypt_data16fil_encryption_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27fil_space_create_crypt_data16fil_encryption_tj
func F__Z27fil_space_create_crypt_data16fil_encryption_tj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t
func F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m *base.Module, l0 int32)

//go:linkname F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t
func F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t
func F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN12fil_system_t20default_encrypt_nextEP11fil_space_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12fil_system_t20default_encrypt_nextEP11fil_space_tbb
func F__ZN12fil_system_t20default_encrypt_nextEP11fil_space_tbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25fil_crypt_read_crypt_dataP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL25fil_crypt_read_crypt_dataP11fil_space_t
func F__ZL25fil_crypt_read_crypt_dataP11fil_space_t(m *base.Module, l0 int32)

//go:linkname F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t
func F__ZL31fil_crypt_complete_rotate_spaceP15rotate_thread_t(m *base.Module, l0 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo11flush_up_toEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11flush_up_toEyj
func F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo14free_page_listEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20fsp_binlog_page_fifo14free_page_listEy
func F__ZN20fsp_binlog_page_fifo14free_page_listEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy
func F__ZN17ibb_file_oob_refs19get_oob_ref_file_noEyP7LF_PINSPy(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data
func F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23ibb_record_in_file_hashyyyP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23ibb_record_in_file_hashyyyP7LF_PINS
func F__Z23ibb_record_in_file_hashyyyP7LF_PINS(m *base.Module, l0 int64, l1 int64, l2 int64) int32

//go:linkname F__Z22binlog_write_up_to_nowv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22binlog_write_up_to_nowv
func F__Z22binlog_write_up_to_nowv(m *base.Module)

//go:linkname F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh
func F__Z15fsp_binlog_openPKc13pfs_os_file_tymjPh(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19binlog_chunk_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19binlog_chunk_readerD2Ev
func F__ZN19binlog_chunk_readerD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc
func F__ZN19binlog_chunk_reader21read_error_corruptionEyyPKc(m *base.Module, l0 int64, l1 int64, l2 int32) int32

//go:linkname F__ZN19binlog_chunk_reader18fetch_current_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader18fetch_current_pageEv
func F__ZN19binlog_chunk_reader18fetch_current_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE
func F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19binlog_chunk_reader4seekEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19binlog_chunk_reader4seekEyy
func F__ZN19binlog_chunk_reader4seekEyy(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZL16scan_for_binlogsPKcP13found_binlogsb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16scan_for_binlogsPKcP13found_binlogsb
func F__ZL16scan_for_binlogsPKcP13found_binlogsb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL28start_binlog_prealloc_threadv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL28start_binlog_prealloc_threadv
func F__ZL28start_binlog_prealloc_threadv(m *base.Module)

//go:linkname F__ZL19binlog_sync_initialv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19binlog_sync_initialv
func F__ZL19binlog_sync_initialv(m *base.Module)

//go:linkname F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy
func F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN23ha_innodb_binlog_readerC2Ebyy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23ha_innodb_binlog_readerC2Ebyy
func F__ZN23ha_innodb_binlog_readerC2Ebyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN23ha_innodb_binlog_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN23ha_innodb_binlog_readerD2Ev
func F__ZN23ha_innodb_binlog_readerD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy
func F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int32

//go:linkname F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec
func F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18mlog_decode_varintPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18mlog_decode_varintPKh
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty
func F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh
func F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb(m *base.Module) int32

//go:linkname F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm
func F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11fil_space_t13set_corruptedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11fil_space_t13set_corruptedEv
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t12try_to_closeEPS_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t12try_to_closeEPS_b
func F__ZN11fil_space_t12try_to_closeEPS_b(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11fil_space_t16prepare_acquiredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11fil_space_t16prepare_acquiredEv
func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32

//go:linkname F__Z21fil_flush_file_spacesv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_flush_file_spacesv
func F__Z21fil_flush_file_spacesv(m *base.Module)

//go:linkname F__Z14fil_space_freejb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fil_space_freejb
func F__Z14fil_space_freejb(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_
func F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21fil_delete_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fil_delete_tablespacej
func F__Z21fil_delete_tablespacej(m *base.Module, l0 int32) int32

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11fil_space_t6renameEPKcbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11fil_space_t6renameEPKcbb
func F__ZN11fil_space_t6renameEPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fsp_flags_try_adjustP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20fsp_flags_try_adjustP11fil_space_tj
func F__Z20fsp_flags_try_adjustP11fil_space_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL30os_file_handle_error_cond_exitPKcS0_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30os_file_handle_error_cond_exitPKcS0_bb
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb
func F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29os_file_delete_if_exists_funcPKcPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z29os_file_delete_if_exists_funcPKcPb
func F__Z29os_file_delete_if_exists_funcPKcPb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19os_file_delete_funcPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19os_file_delete_funcPKc
func F__Z19os_file_delete_funcPKc(m *base.Module, l0 int32)

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_get_sizei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_get_sizei
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64

//go:linkname F__Z16os_file_set_sizePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16os_file_set_sizePKciyb
func F__Z16os_file_set_sizePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__Z34os_aio_wait_until_no_pending_readsb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34os_aio_wait_until_no_pending_readsb
func F__Z34os_aio_wait_until_no_pending_readsb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t19page_cleaner_wakeupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t19page_cleaner_wakeupEb
func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z20buf_flush_list_spaceP11fil_space_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_list_spaceP11fil_space_tPm
func F__Z20buf_flush_list_spaceP11fil_space_tPm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15buf_flush_aheadyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15buf_flush_aheadyb
func F__Z15buf_flush_aheadyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZNK10buf_pool_t16print_flush_infoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10buf_pool_t16print_flush_infoEv
func F__ZNK10buf_pool_t16print_flush_infoEv(m *base.Module)

//go:linkname F__ZL28buf_flush_list_holding_mutexmy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28buf_flush_list_holding_mutexmy
func F__ZL28buf_flush_list_holding_mutexmy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZL16buf_do_LRU_batchmP16flush_counters_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16buf_do_LRU_batchmP16flush_counters_t
func F__ZL16buf_do_LRU_batchmP16flush_counters_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18log_checkpoint_lowyy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18log_checkpoint_lowyy
func F__ZL18log_checkpoint_lowyy(m *base.Module, l0 int64, l1 int64)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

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

//go:linkname F__ZN5mtr_t7releaseEPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t7releaseEPKv
func F__ZN5mtr_t7releaseEPKv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9page_lockEP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t9page_lockEP11buf_block_tm
func F__ZN5mtr_t9page_lockEP11buf_block_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11page_createP11buf_block_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11page_createP11buf_block_tP5mtr_tb
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t
func F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb
func F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t
func F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t
func F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z31dict_get_and_save_data_dir_pathP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z31dict_get_and_save_data_dir_pathP12dict_table_t
func F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE
func F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z24dict_tables_have_same_dbPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24dict_tables_have_same_dbPKcS0_
func F__Z24dict_tables_have_same_dbPKcS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11mdl_releaseP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11mdl_releaseP3THDP10MDL_ticket
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket
func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t
func F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12dict_table_t12add_to_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12dict_table_t12add_to_cacheEv
func F__ZN12dict_table_t12add_to_cacheEv(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb
func F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t
func F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t
func F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc
func F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12dict_fs2utf8PKcPcmS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dict_fs2utf8PKcPcmS1_m
func F__Z12dict_fs2utf8PKcPcmS1_m(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12mem_heap_dupP16mem_block_info_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12mem_heap_dupP16mem_block_info_tPKvm
func F__Z12mem_heap_dupP16mem_block_info_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12row_log_freeP9row_log_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12row_log_freeP9row_log_t
func F__Z12row_log_freeP9row_log_t(m *base.Module, l0 int32)

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK12dict_index_t14get_n_nullableEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12dict_index_t14get_n_nullableEm
func F__ZNK12dict_index_t14get_n_nullableEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb
func F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL8buf_loadv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL8buf_loadv
func F__ZL8buf_loadv(m *base.Module)

//go:linkname F__ZL8buf_dumpm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL8buf_dumpm
func F__ZL8buf_dumpm(m *base.Module, l0 int32)

//go:linkname F__ZL15buf_dump_status15status_severityPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15buf_dump_status15status_severityPKcz
func F__ZL15buf_dump_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN15page_hash_latch14read_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15page_hash_latch14read_lock_waitEv
func F__ZN15page_hash_latch14read_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN15page_hash_latch15write_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15page_hash_latch15write_lock_waitEv
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z21buf_page_is_corruptedbPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21buf_page_is_corruptedbPKhj
func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb
func F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__Z24buf_LRU_old_ratio_updatejb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24buf_LRU_old_ratio_updatejb
func F__Z24buf_LRU_old_ratio_updatejb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19mem_heap_printf_lowPcPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19mem_heap_printf_lowPcPKcPv
func F__ZL19mem_heap_printf_lowPcPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z38trx_i_s_possibly_fetch_data_into_cachev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38trx_i_s_possibly_fetch_data_into_cachev
func F__Z38trx_i_s_possibly_fetch_data_into_cachev(m *base.Module) int32

//go:linkname F__Z24trx_i_s_cache_start_readv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24trx_i_s_cache_start_readv
func F__Z24trx_i_s_cache_start_readv(m *base.Module)

//go:linkname F__Z27trx_i_s_cache_get_rows_used9i_s_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27trx_i_s_cache_get_rows_used9i_s_table
func F__Z27trx_i_s_cache_get_rows_used9i_s_table(m *base.Module, l0 int32) int32

//go:linkname F__Z25trx_i_s_cache_get_nth_row9i_s_tablem github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25trx_i_s_cache_get_nth_row9i_s_tablem
func F__Z25trx_i_s_cache_get_nth_row9i_s_tablem(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm
func F__Z22trx_i_s_create_lock_idPK15i_s_locks_row_tPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10log_file_t5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10log_file_t5closeEv
func F__ZN10log_file_t5closeEv(m *base.Module, l0 int32)

//go:linkname F__Z18log_resize_releasev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18log_resize_releasev
func F__Z18log_resize_releasev(m *base.Module)

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__ZL18log_resize_acquirev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18log_resize_acquirev
func F__ZL18log_resize_acquirev(m *base.Module)

//go:linkname F__Z17get_log_file_pathPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17get_log_file_pathPKc
func F__Z17get_log_file_pathPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_pool_t23get_oldest_modificationEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10buf_pool_t23get_oldest_modificationEy
func F__ZN10buf_pool_t23get_oldest_modificationEy(m *base.Module, l0 int64) int64

//go:linkname F__Z24log_buffer_flush_to_diskb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24log_buffer_flush_to_diskb
func F__Z24log_buffer_flush_to_diskb(m *base.Module, l0 int32)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9trx_sys_t18recovery_prune_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9trx_sys_t18recovery_prune_lowEv
func F__ZN9trx_sys_t18recovery_prune_lowEv(m *base.Module) int32

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv
func F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13rw_trx_vector12register_trxEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13rw_trx_vector12register_trxEP5trx_t
func F__ZN13rw_trx_vector12register_trxEP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__Z20trx_free_at_shutdownP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20trx_free_at_shutdownP5trx_t
func F__Z20trx_free_at_shutdownP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t4findEP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t4findEP5trx_tyb
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIybEENS_19__map_value_compareIyS2_NS_4lessIyEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeINS_12__value_typeIybEENS_19__map_value_compareIyS2_NS_4lessIyEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIybEENS_19__map_value_compareIyS2_NS_4lessIyEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5trx_t11evict_tableEyb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5trx_t11evict_tableEyb
func F__ZN5trx_t11evict_tableEyb(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN5trx_t14commit_cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t14commit_cleanupEv
func F__ZN5trx_t14commit_cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t14commit_persistEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t14commit_persistEv
func F__ZN5trx_t14commit_persistEv(m *base.Module, l0 int32)

//go:linkname F__ZL13trx_start_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13trx_start_lowP5trx_tb
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z31trx_start_if_not_started_xa_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31trx_start_if_not_started_xa_lowP5trx_tb
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24fts_ast_create_node_operPv14fts_ast_oper_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24fts_ast_create_node_operPv14fts_ast_oper_t
func F__Z24fts_ast_create_node_operPv14fts_ast_oper_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t
func F__Z24fts_ast_create_node_termPvPK16fts_ast_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24fts_ast_create_node_listPvP14fts_ast_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24fts_ast_create_node_listPvP14fts_ast_node_t
func F__Z24fts_ast_create_node_listPvP14fts_ast_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_
func F__Z16fts_ast_add_nodeP14fts_ast_node_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t
func F__Z31fts_ast_create_node_subexp_listPvP14fts_ast_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t
func F__Z25fts_ast_term_set_wildcardP14fts_ast_node_t(m *base.Module, l0 int32)

//go:linkname F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm
func F__Z25fts_ast_text_set_distanceP14fts_ast_node_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb
func F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti
func F__Z20fts_ast_string_to_ulPK16fts_ast_string_ti(m *base.Module, l0 int32) int32

//go:linkname F__ZL14yy_fatal_errorPKcPv_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL14yy_fatal_errorPKcPv_1
func F__ZL14yy_fatal_errorPKcPv_1(m *base.Module, l0 int32)

//go:linkname F__Z13fts0blex_initPPv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z13fts0blex_initPPv
func F__Z13fts0blex_initPPv(m *base.Module, l0 int32)

//go:linkname F__ZL14yy_fatal_errorPKcPv_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14yy_fatal_errorPKcPv_2
func F__ZL14yy_fatal_errorPKcPv_2(m *base.Module, l0 int32)

//go:linkname F__ZL14yysyntax_errorPmPPcPsi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL14yysyntax_errorPmPPcPsi
func F__ZL14yysyntax_errorPmPPcPsi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL23fts_query_add_word_freqP11fts_query_tPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23fts_query_add_word_freqP11fts_query_tPK12fts_string_t
func F__ZL23fts_query_add_word_freqP11fts_query_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15fts_query_unionP11fts_query_tP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15fts_query_unionP11fts_query_tP12fts_string_t
func F__ZL15fts_query_unionP11fts_query_tP12fts_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL16i_s_cmp_fill_lowP3THDP10TABLE_LISTP4Itemm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16i_s_cmp_fill_lowP3THDP10TABLE_LISTP4Itemm
func F__ZL16i_s_cmp_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm
func F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z30innobase_create_background_thdPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30innobase_create_background_thdPKc
func F__Z30innobase_create_background_thdPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z21thd_lock_wait_timeoutP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21thd_lock_wait_timeoutP3THD
func F__Z21thd_lock_wait_timeoutP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z15dtype_get_mblenmmPjS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15dtype_get_mblenmmPjS_
func F__Z15dtype_get_mblenmmPjS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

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

//go:linkname F__ZL20build_template_fieldP14row_prebuilt_tP12dict_index_tS2_P5TABLEPK5Fieldmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20build_template_fieldP14row_prebuilt_tP12dict_index_tS2_P5TABLEPK5Fieldmm
func F__ZL20build_template_fieldP14row_prebuilt_tP12dict_index_tS2_P5TABLEPK5Fieldmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD
func F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE
func F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m
func F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_
func F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_
func F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11rec_printerD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11rec_printerD1Ev
func F__ZN11rec_printerD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z7ib_errfP3THD14ib_log_level_tjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z7ib_errfP3THD14ib_log_level_tjPKcz
func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z24innodb_decryption_failedP3THDP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24innodb_decryption_failedP3THDP12dict_table_t
func F__Z24innodb_decryption_failedP3THDP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t
func F__ZL25innodb_monitor_set_optionPK14monitor_info_t12mon_option_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8feedback13fill_feedbackEP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8feedback13fill_feedbackEP3THDP10TABLE_LISTP4Item
func F__ZN8feedback13fill_feedbackEP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Transparent_file9init_buffEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Transparent_file9init_buffEi
func F__ZN16Transparent_file9init_buffEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7ha_tina6repairEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7ha_tina6repairEP3THDP15st_ha_check_opt
func F__ZN7ha_tina6repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7ha_tina16find_current_rowEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7ha_tina16find_current_rowEPh
func F__ZN7ha_tina16find_current_rowEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7ha_tina12encode_quoteEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7ha_tina12encode_quoteEPKh
func F__ZN7ha_tina12encode_quoteEPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZN7ha_tina12chain_appendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7ha_tina12chain_appendEv
func F__ZN7ha_tina12chain_appendEv(m *base.Module, l0 int32) int32

//go:linkname F_hp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_clear
func F_hp_clear(m *base.Module, l0 int32)

//go:linkname F_hp_rec_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_hp_rec_key_cmp
func F_hp_rec_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_hp_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_hp_free
func F_hp_free(m *base.Module, l0 int32)

//go:linkname F_hp_close github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_close
func F_hp_close(m *base.Module, l0 int32) int32

//go:linkname F_myrg_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_myrg_reset
func F_myrg_reset(m *base.Module, l0 int32) int32

//go:linkname F__myrg_mi_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__myrg_mi_read_record
func F__myrg_mi_read_record(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_myrg_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_myrg_rkey
func F_myrg_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b
func F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_field_packable_row4packEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN23Item_field_packable_row4packEv
func F__ZN23Item_field_packable_row4packEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Field_sys_refcursor14update_to_nullEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Field_sys_refcursor14update_to_nullEb
func F__ZN19Field_sys_refcursor14update_to_nullEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Field_sys_refcursor22update_to_not_null_refEy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Field_sys_refcursor22update_to_not_null_refEy
func F__ZN19Field_sys_refcursor22update_to_not_null_refEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNK5Inet49to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Inet49to_stringEPcm
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i
func F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none
func F__ZN8MDL_wait10timed_waitEP17MDL_context_ownerP8timespecbPK19PSI_stage_info_none(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration
func F__ZN11MDL_context11find_ticketEP11MDL_requestP17enum_mdl_duration(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MDL_context16try_acquire_lockEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context16try_acquire_lockEP11MDL_request
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12clone_ticketEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11MDL_context12clone_ticketEP11MDL_request
func F__ZN11MDL_context12clone_ticketEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context13find_deadlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context13find_deadlockEv
func F__ZN11MDL_context13find_deadlockEv(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd
func F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket
func F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context14get_lock_ownerEP7MDL_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context14get_lock_ownerEP7MDL_key
func F__ZN11MDL_context14get_lock_ownerEP7MDL_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv
func F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv
func F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv(m *base.Module, l0 int32)

//go:linkname F__ZN7handler21multi_range_read_infoEjjjjPjS0_P13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21multi_range_read_infoEjjjjPjS0_P13Cost_estimate
func F__ZN7handler21multi_range_read_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate
func F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate
func F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int64

//go:linkname F__Z23optimize_semijoin_nestsP4JOINy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23optimize_semijoin_nestsP4JOINy
func F__Z23optimize_semijoin_nestsP4JOINy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE
func F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root
func F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root
func F__ZL13set_one_valueP25st_ha_create_table_optionP3THDPKN19engine_option_value5ValueEPvbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26parse_engine_table_optionsP3THDP10handlertonP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26parse_engine_table_optionsP3THDP10handlertonP11TABLE_SHARE
func F__Z26parse_engine_table_optionsP3THDP10handlertonP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19engine_option_value8frm_readEPKhS1_PPS_S3_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19engine_option_value8frm_readEPKhS1_PPS_S3_P11st_mem_root
func F__ZN19engine_option_value8frm_readEPKhS1_PPS_S3_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Apc_target20process_apc_requestsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Apc_target20process_apc_requestsEb
func F__ZN10Apc_target20process_apc_requestsEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer12start_objectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Json_writer12start_objectEv
func F__ZN11Json_writer12start_objectEv(m *base.Module, l0 int32)

//go:linkname F__ZN29Single_line_formatting_helper17disable_and_flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN29Single_line_formatting_helper17disable_and_flushEv
func F__ZN29Single_line_formatting_helper17disable_and_flushEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer13start_elementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer13start_elementEv
func F__ZN11Json_writer13start_elementEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer11start_arrayEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer11start_arrayEv
func F__ZN11Json_writer11start_arrayEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer10end_objectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10end_objectEv
func F__ZN11Json_writer10end_objectEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer9end_arrayEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer9end_arrayEv
func F__ZN11Json_writer9end_arrayEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer10add_memberEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer10add_memberEPKc
func F__ZN11Json_writer10add_memberEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Json_writer6add_llEx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Json_writer6add_llEx
func F__ZN11Json_writer6add_llEx(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer16add_unquoted_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer16add_unquoted_strEPKcm
func F__ZN11Json_writer16add_unquoted_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Json_writer7add_ullEy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer7add_ullEy
func F__ZN11Json_writer7add_ullEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer10add_doubleEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10add_doubleEd
func F__ZN11Json_writer10add_doubleEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN11Json_writer8add_nullEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer8add_nullEv
func F__ZN11Json_writer8add_nullEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer7add_strEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer7add_strEPKc
func F__ZN11Json_writer7add_strEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strERK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer7add_strERK6String
func F__ZN11Json_writer7add_strERK6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21rpl_binlog_state_base4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_base4initEv
func F__ZN21rpl_binlog_state_base4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base12reset_nolockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21rpl_binlog_state_base12reset_nolockEv
func F__ZN21rpl_binlog_state_base12reset_nolockEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_baseD2Ev
func F__ZN21rpl_binlog_state_baseD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid
func F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21rpl_binlog_state_base11load_nolockEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21rpl_binlog_state_base11load_nolockEPS_
func F__ZN21rpl_binlog_state_base11load_nolockEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16rpl_binlog_state11drop_domainEP16st_dynamic_arrayP21rpl_binlog_state_basePcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16rpl_binlog_state11drop_domainEP16st_dynamic_arrayP21rpl_binlog_state_basePcm
func F__ZN16rpl_binlog_state11drop_domainEP16st_dynamic_arrayP21rpl_binlog_state_basePcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj
func F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN17Gtid_index_writer5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Gtid_index_writer5closeEv
func F__ZN17Gtid_index_writer5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj
func F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL8push_strP3THDP4ListI4ItemEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8push_strP3THDP4ListI4ItemEPKc
func F__ZL8push_strP3THDP4ListI4ItemEPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb
func F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN20Explain_table_accessD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20Explain_table_accessD2Ev
func F__ZN20Explain_table_accessD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN20Explain_quick_select9print_keyEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20Explain_quick_select9print_keyEP6String
func F__ZN20Explain_quick_select9print_keyEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL10write_itemP11Json_writerP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL10write_itemP11Json_writerP4Item
func F__ZL10write_itemP11Json_writerP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18trace_engine_statsP7handlerP11Json_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18trace_engine_statsP7handlerP11Json_writer
func F__ZL18trace_engine_statsP7handlerP11Json_writer(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20Explain_quick_select21print_extra_recursiveEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Explain_quick_select21print_extra_recursiveEP6String
func F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20Explain_quick_select13print_key_lenEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20Explain_quick_select13print_key_lenEP6String
func F__ZN20Explain_quick_select13print_key_lenEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17print_explain_rowP18select_result_sinkhbjPKcS2_S2_9join_typeP11String_listS2_S2_S2_PyPddS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17print_explain_rowP18select_result_sinkhbjPKcS2_S2_9join_typeP11String_listS2_S2_S2_PyPddS2_
func F__ZL17print_explain_rowP18select_result_sinkhbjPKcS2_S2_9join_typeP11String_listS2_S2_S2_PyPddS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 float64, l13 int32)

//go:linkname F__Z20delete_explain_queryP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20delete_explain_queryP3LEX
func F__Z20delete_explain_queryP3LEX(m *base.Module, l0 int32)

//go:linkname F__ZN16Filesort_tracker18print_json_membersEP11Json_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Filesort_tracker18print_json_membersEP11Json_writer
func F__ZN16Filesort_tracker18print_json_membersEP11Json_writer(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string
func F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation
func F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation
func F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context
func F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string
func F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t
func F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK9Timestamp9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Timestamp9to_nativeEP6Nativej
func F__ZNK9Timestamp9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej
func F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj
func F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5VSec9C2EP3THDP4ItemPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5VSec9C2EP3THDP4ItemPKcy
func F__ZN5VSec9C2EP3THDP4ItemPKcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi
func F__ZN19Interval_DDhhmmssff37push_warning_wrong_or_truncated_valueEP3THDRK7ErrConvi(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8Datetime19round_or_invalidateEP3THDjPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Datetime19round_or_invalidateEP3THDjPi
func F__ZN8Datetime19round_or_invalidateEP3THDjPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t
func F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj
func F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt
func F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK12Type_handler13Item_send_strEP4ItemP8ProtocolP8st_value github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler13Item_send_strEP4ItemP8ProtocolP8st_value
func F__ZNK12Type_handler13Item_send_strEP4ItemP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL21wrong_precision_errorjP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21wrong_precision_errorjP4Itemj
func F__ZL21wrong_precision_errorjP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Binary_stringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_stringD2Ev
func F__ZN13Binary_stringD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN14Item_composite19illegal_method_callEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Item_composite19illegal_method_callEPKc
func F__ZN14Item_composite19illegal_method_callEPKc(m *base.Module)

//go:linkname F__ZNK10StringPack6unpackEPhPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10StringPack6unpackEPhPKhS2_j
func F__ZNK10StringPack6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item
func F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj
func F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z8tc_purgev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z8tc_purgev
func F__Z8tc_purgev(m *base.Module)

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__Z9tdc_purgeb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9tdc_purgeb
func F__Z9tdc_purgeb(m *base.Module, l0 int32)

//go:linkname F__Z14tdc_lock_shareP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14tdc_lock_shareP3THDPKcS2_
func F__Z14tdc_lock_shareP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11TDC_element12flush_unusedEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11TDC_element12flush_unusedEb
func F__ZN11TDC_element12flush_unusedEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16tdc_remove_tableP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16tdc_remove_tableP3THDPKcS2_
func F__Z16tdc_remove_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_encryption_scheme_encrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_encryption_scheme_encrypt
func F_encryption_scheme_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32

//go:linkname F_encryption_scheme_decrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_encryption_scheme_decrypt
func F_encryption_scheme_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32

//go:linkname F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv
func F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv(m *base.Module, l0 int32)

//go:linkname F__ZN20Frame_range_n_bottom18walk_till_non_peerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Frame_range_n_bottom18walk_till_non_peerEv
func F__ZN20Frame_range_n_bottom18walk_till_non_peerEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8SEQUENCE18read_stored_valuesEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8SEQUENCE18read_stored_valuesEP5TABLE
func F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19sequence_definition5writeEP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19sequence_definition5writeEP5TABLEb
func F__ZN19sequence_definition5writeEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20drop_temporary_tableEP5TABLEPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD20drop_temporary_tableEP5TABLEPbb
func F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14backup_log_ddlPK15backup_log_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14backup_log_ddlPK15backup_log_info
func F__Z14backup_log_ddlPK15backup_log_info(m *base.Module, l0 int32)

//go:linkname F__Z24get_table_name_for_tracePK13st_join_tableP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24get_table_name_for_tracePK13st_join_tableP6String
func F__Z24get_table_name_for_tracePK13st_join_tableP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer14add_table_nameEPK5TABLE
func F__ZN11Json_writer14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15trace_conditionP3THDPKcS2_P4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15trace_conditionP3THDPKcS2_P4ItemS2_
func F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11Json_writer7add_strEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer7add_strEP4Item
func F__ZN11Json_writer7add_strEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16xid_cache_insertP5xid_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16xid_cache_insertP5xid_t
func F__Z16xid_cache_insertP5xid_t(m *base.Module, l0 int32)

//go:linkname F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv
func F__ZN22Histogram_json_builder30finalize_bucket_with_end_valueEPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Histogram_json_builder19append_column_valueEPvb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Histogram_json_builder19append_column_valueEPvb
func F__ZN22Histogram_json_builder19append_column_valueEPvb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm
func F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr
func F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule
func F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb
func F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23resolve_optimizer_hintsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX23resolve_optimizer_hintsEv
func F__ZN3LEX23resolve_optimizer_hintsEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path9from_textERK16system_variablesP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path9from_textERK16system_variablesP6String
func F__ZN8Sql_path9from_textERK16system_variablesP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK8Sql_path11lex_cstringEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK8Sql_path11lex_cstringEP11st_mem_root
func F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8Sql_pathD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_pathD2Ev
func F__ZN8Sql_pathD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String
func F__ZN26Condition_information_item21make_utf8_string_itemEP3THDPK6String(m *base.Module, l0 int32, l1 int32) int32
