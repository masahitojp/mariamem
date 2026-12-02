package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	_ "unsafe"
)

//go:linkname F___pthread_self_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_self_internal
func F___pthread_self_internal(m *base.Module) int32

//go:linkname F_strlen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strlen
func F_strlen(m *base.Module, l0 int32) int32

//go:linkname F___wasi_clock_time_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_clock_time_get
func F___wasi_clock_time_get(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___wasi_fd_fdstat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_fd_fdstat_get
func F___wasi_fd_fdstat_get(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_fd_fdstat_set_flags github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_fd_fdstat_set_flags
func F___wasi_fd_fdstat_set_flags(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_fd_read github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_read
func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_path_filestat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_path_filestat_get
func F___wasi_path_filestat_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_poll_oneoff github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_poll_oneoff
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_sock_send github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_sock_send
func F___wasi_sock_send(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_fd_fdflags_set github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wasi_fd_fdflags_set
func F___wasi_fd_fdflags_set(m *base.Module, l0 int32) int32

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

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___lshrti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___lshrti3
func F___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F_vfprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_vfprintf
func F_vfprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pop_arg github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pop_arg
func F_pop_arg(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F___lseek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lseek
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___udivti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___udivti3
func F___udivti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)

//go:linkname F___multi3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___multi3
func F___multi3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F_rmdir github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rmdir
func F_rmdir(m *base.Module, l0 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getenv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_getenv
func F_getenv(m *base.Module, l0 int32) int32

//go:linkname F_strchr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strchr
func F_strchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fopen
func F_fopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fflush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fflush
func F_fflush(m *base.Module, l0 int32) int32

//go:linkname F_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fclose
func F_fclose(m *base.Module, l0 int32) int32

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mariamem_init_mark github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mariamem_init_mark
func F_mariamem_init_mark(m *base.Module, l0 int32)

//go:linkname F___wrap_open github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wrap_open
func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_routine_scalar github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_routine_scalar
func F_routine_scalar(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_routine_statement github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_routine_statement
func F_routine_statement(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_routine_failure github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_routine_failure
func F_routine_failure(m *base.Module, l0 int32, l1 int32)

//go:linkname F_issue65_shutdown github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_issue65_shutdown
func F_issue65_shutdown(m *base.Module, l0 int32) int32

//go:linkname F_routine_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_routine_result
func F_routine_result(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm
func F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32)

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Unwind_RaiseException github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Unwind_RaiseException
func F__Unwind_RaiseException(m *base.Module, l0 int32) int32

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

//go:linkname F___cxa_current_primary_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___cxa_current_primary_exception
func F___cxa_current_primary_exception(m *base.Module) int32

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

//go:linkname F__ZSt11__terminatePFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt11__terminatePFvvE
func F__ZSt11__terminatePFvvE(m *base.Module, l0 int32)

//go:linkname F__ZSt12__unexpectedPFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZSt12__unexpectedPFvvE
func F__ZSt12__unexpectedPFvvE(m *base.Module, l0 int32)

//go:linkname F__Znwm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Znwm
func F__Znwm(m *base.Module, l0 int32) int32

//go:linkname F__ZnwmSt11align_val_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZnwmSt11align_val_t
func F__ZnwmSt11align_val_t(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_strtoull github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtoull
func F_strtoull(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strtol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtol
func F_strtol(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___floatscan github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___floatscan
func F___floatscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F_fputwc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fputwc
func F_fputwc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZNSt11logic_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__221__throw_runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__221__throw_runtime_errorEPKc
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc
func F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__29to_stringEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__29to_stringEj
func F__ZNSt3__29to_stringEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__29to_stringEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__29to_stringEy
func F__ZNSt3__29to_stringEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZNKSt3__215error_condition7messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__215error_condition7messageEv
func F__ZNKSt3__215error_condition7messageEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZNSt3__25mutexD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__25mutexD2Ev
func F__ZNSt3__25mutexD2Ev(m *base.Module, l0 int32) int32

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

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr
func F__ZNSt3__217__assoc_sub_state13set_exceptionESt13exception_ptr(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26thread4joinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26thread4joinEv
func F__ZNSt3__26thread4joinEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__219__thread_local_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__219__thread_local_dataEv
func F__ZNSt3__219__thread_local_dataEv(m *base.Module) int32

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__thread_structD2Ev
func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager8dispatchERK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager8dispatchERK5Frame
func F__ZN7Manager8dispatchERK5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager15captureCompleteERK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7Manager15captureCompleteERK5Frame
func F__ZN7Manager15captureCompleteERK5Frame(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager4emitE5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager4emitE5Frame
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7ManagerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7ManagerD2Ev
func F__ZN7ManagerD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev
func F__ZNSt3__25arrayINS_10shared_ptrI7SessionEELm16EED2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL10send_frameRK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL10send_frameRK5Frame
func F__ZL10send_frameRK5Frame(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_
func F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE0_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE0_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_
func F__ZNSt3__26threadC2IZN7Manager5startEvEUlvE0_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32)

//go:linkname F__ZN7Manager12cancelLockedEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager12cancelLockedEi
func F__ZN7Manager12cancelLockedEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F_dtoa github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_dtoa
func F_dtoa(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_mult github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mult
func F_mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_multadd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_multadd
func F_multadd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_my_hash_sort_simple github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_sort_simple
func F_my_hash_sort_simple(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_generic github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnncollsp_onelevel_generic
func F_my_uca_strnncollsp_onelevel_generic(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnxfrm_onelevel_ucs2
func F_my_uca_strnxfrm_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnxfrm_nopad_onelevel_ucs2
func F_my_uca_strnxfrm_nopad_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_level_booster_simple_prefix_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_level_booster_simple_prefix_cmp
func F_my_uca_level_booster_simple_prefix_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_strnxfrm_onelevel_utf8mb3
func F_my_uca_strnxfrm_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_strnncollsp_nchars_onelevel_utf8mb4
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_no_contractions_utf8mb4
func F_my_uca_scanner_next_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnxfrm_nopad_onelevel_utf16
func F_my_uca_strnxfrm_nopad_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_wildcmp_mb_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_wildcmp_mb_impl
func F_my_wildcmp_mb_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_realpath github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_realpath
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_connect
func F_connect(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_cleanup_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_cleanup_dirname
func F_cleanup_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_init_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_alloc_root
func F_init_alloc_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_reset_root_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_reset_root_defaults
func F_reset_root_defaults(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_alloc_root
func F_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_multi_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_multi_alloc_root
func F_multi_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_free_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_free_root
func F_free_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F_memdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_memdup_root
func F_memdup_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_safe_lexcstrdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_safe_lexcstrdup_root
func F_safe_lexcstrdup_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_lex_string_casedn_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lex_string_casedn_root
func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pop_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pop_dynamic
func F_pop_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_set_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_set_dynamic
func F_set_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_get_dynamic
func F_get_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_mem_root_dynamic_array_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mem_root_dynamic_array_init
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_my_hash_init2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_init2
func F_my_hash_init2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_my_hash_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_hash_reset
func F_my_hash_reset(m *base.Module, l0 int32)

//go:linkname F_my_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_hash_search
func F_my_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_insert
func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hash_element
func F_my_hash_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___get_locale github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___get_locale
func F___get_locale(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcasecmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_strcasecmp
func F_strcasecmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_closedir github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_closedir
func F_closedir(m *base.Module, l0 int32)

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_dirend github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_dirend
func F_my_dirend(m *base.Module, l0 int32)

//go:linkname F_my_dir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_dir
func F_my_dir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_stat
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_open github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_open
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_close github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_close
func F_my_close(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_read
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_get_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_charset
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_my_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_strdup
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_convert_using_func github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_convert_using_func
func F_my_convert_using_func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sscanf
func F_sscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_CRL_Entry_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CRL_Entry_free
func F_CRL_Entry_free(m *base.Module, l0 int32)

//go:linkname F_CheckCertCRL_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_CheckCertCRL_ex
func F_CheckCertCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_BufferLoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BufferLoadCRL
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_StoreCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_StoreCRL
func F_StoreCRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_IsTLS github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_IsTLS
func F_IsTLS(m *base.Module, l0 int32) int32

//go:linkname F_InitSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitSuites
func F_InitSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32)

//go:linkname F_FreeSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL_Ctx
func F_FreeSSL_Ctx(m *base.Module, l0 int32)

//go:linkname F_AllocateCtxSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocateCtxSuites
func F_AllocateCtxSuites(m *base.Module, l0 int32) int32

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_RsaSign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_RsaSign
func F_RsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_VerifyRsaSign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_VerifyRsaSign
func F_VerifyRsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_EccMakeKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_EccMakeKey
func F_EccMakeKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_AllocKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocKey
func F_AllocKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_FreeHandshakeResources github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeHandshakeResources
func F_FreeHandshakeResources(m *base.Module, l0 int32)

//go:linkname F_LowResTimer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_LowResTimer
func F_LowResTimer(m *base.Module) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_AddPacketInfo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddPacketInfo
func F_AddPacketInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_CheckVersion github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_CheckVersion
func F_CheckVersion(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_CompleteServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_CompleteServerHello
func F_CompleteServerHello(m *base.Module, l0 int32) int32

//go:linkname F_HashSkeData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_HashSkeData
func F_HashSkeData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DecodePrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DecodePrivateKey
func F_DecodePrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ProcessReplyEx github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ProcessReplyEx
func F_ProcessReplyEx(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SendData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendData
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ReceiveData github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ReceiveData
func F_ReceiveData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DhSetKey
func F_DhSetKey(m *base.Module, l0 int32) int32

//go:linkname F_SendHandshakeMsg github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendHandshakeMsg
func F_SendHandshakeMsg(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ReEncodeSig github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ReEncodeSig
func F_ReEncodeSig(m *base.Module, l0 int32) int32

//go:linkname F_GetCipherSpec github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_GetCipherSpec
func F_GetCipherSpec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SetKeysSide github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SetKeysSide
func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CTX_set_groups github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_CTX_set_groups
func F_wolfSSL_CTX_set_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_set_groups github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_set_groups
func F_wolfSSL_set_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_ValidateSupportedCurves github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_ValidateSupportedCurves
func F_TLSX_ValidateSupportedCurves(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_UseSecureRenegotiation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_UseSecureRenegotiation
func F_TLSX_UseSecureRenegotiation(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_SetSupported github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_KeyShare_SetSupported
func F_TLSX_KeyShare_SetSupported(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_Setup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_Setup
func F_TLSX_KeyShare_Setup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_GetSize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_GetSize
func F_TLSX_GetSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Parse
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_BioReceiveInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_BioReceiveInternal
func F_BioReceiveInternal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___fseeko github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___fseeko
func F___fseeko(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_atoi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_atoi
func F_atoi(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_CipherInit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherInit
func F_wolfSSL_EVP_CipherInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EVP_CIPHER_CTX_cleanup
func F_wolfSSL_EVP_CIPHER_CTX_cleanup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_free
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_free
func F_wolfSSL_RSA_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_free
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32)

//go:linkname F__DH_compute_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__DH_compute_key
func F__DH_compute_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_SetRsaInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_SetRsaInternal
func F_SetRsaInternal(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ECDSA_sign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ECDSA_sign
func F_wolfSSL_ECDSA_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_ECDSA_SIG_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ECDSA_SIG_free
func F_wolfSSL_ECDSA_SIG_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_verify_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_verify_mgf
func F_wolfSSL_RSA_verify_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wolfSSL_ECDSA_SIG_new github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_ECDSA_SIG_new
func F_wolfSSL_ECDSA_SIG_new(m *base.Module) int32

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_generate_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_RSA_generate_key
func F_wolfSSL_RSA_generate_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_RSA_To_Der_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_To_Der_ex
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_KEY_generate_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EC_KEY_generate_key
func F_wolfSSL_EC_KEY_generate_key(m *base.Module, l0 int32) int32

//go:linkname F_ECC_populate_EVP_PKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ECC_populate_EVP_PKEY
func F_ECC_populate_EVP_PKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_DH_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_DH_new
func F_wolfSSL_DH_new(m *base.Module) int32

//go:linkname F_wolfSSL_DH_generate_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_DH_generate_key
func F_wolfSSL_DH_generate_key(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_RSA_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_new_ex
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfssl_evp_digest_pk_final github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_evp_digest_pk_final
func F_wolfssl_evp_digest_pk_final(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_OBJ_NAME_do_all github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_NAME_do_all
func F_wolfSSL_OBJ_NAME_do_all(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_CTX_load_verify_buffer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_CTX_load_verify_buffer_ex
func F_wolfSSL_CTX_load_verify_buffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ProcessFile github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ProcessFile
func F_ProcessFile(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_GetCAByAKID github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetCAByAKID
func F_GetCAByAKID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_EvictSessionFromCache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_EvictSessionFromCache
func F_EvictSessionFromCache(m *base.Module, l0 int32)

//go:linkname F_AddSessionToCache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddSessionToCache
func F_AddSessionToCache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_X509_NAME_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_copy
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_loadX509orX509REQFromPemBio github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_loadX509orX509REQFromPemBio
func F_loadX509orX509REQFromPemBio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_bn_set_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_bn_set_value
func F_wolfssl_bn_set_value(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_copy
func F_wolfSSL_ASN1_STRING_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_TIME_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_TIME_to_tm
func F_wolfSSL_ASN1_TIME_to_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_TIME_adj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_ASN1_TIME_adj
func F_wolfSSL_ASN1_TIME_adj(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_pem_write_rsa_public_key github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_pem_write_rsa_public_key
func F_wolfssl_pem_write_rsa_public_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_read_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_read_bio
func F_wolfssl_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_read
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_PEM_read_RSA_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_PEM_read_RSA_PUBKEY
func F_wolfSSL_PEM_read_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_PEM_write_mem_RSAPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_PEM_write_mem_RSAPrivateKey
func F_wolfSSL_PEM_write_mem_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_BIO_get_len github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_get_len
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_Cleanup
func F_wolfSSL_Cleanup(m *base.Module) int32

//go:linkname F_wolfSSL_accept github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_accept
func F_wolfSSL_accept(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_connect
func F_wolfSSL_connect(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_read github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_read
func F_wolfSSL_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_shutdown github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_shutdown
func F_wolfSSL_shutdown(m *base.Module, l0 int32) int32

//go:linkname F_wolfssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_set_tmp_dh
func F_wolfssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ws_ctx_ssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ws_ctx_ssl_set_tmp_dh
func F_ws_ctx_ssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ssl_set_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ssl_set_bio
func F_ssl_set_bio(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_createExtFromStr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_createExtFromStr
func F_createExtFromStr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_d2i_X509_fp_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_d2i_X509_fp_ex
func F_wolfSSL_d2i_X509_fp_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_time_adj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_time_adj
func F_wolfSSL_X509_time_adj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_ALGOR_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_ALGOR_free
func F_wolfSSL_X509_ALGOR_free(m *base.Module, l0 int32)

//go:linkname F_x509_get1_aia_by_method github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_x509_get1_aia_by_method
func F_x509_get1_aia_by_method(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_ATTRIBUTE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_ATTRIBUTE_free
func F_wolfSSL_X509_ATTRIBUTE_free(m *base.Module, l0 int32)

//go:linkname F_DeriveTls13Keys github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DeriveTls13Keys
func F_DeriveTls13Keys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_BuildTls13Message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildTls13Message
func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_DoTls13ServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DoTls13ServerHello
func F_DoTls13ServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SendTls13KeyUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SendTls13KeyUpdate
func F_SendTls13KeyUpdate(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_connect_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_connect_TLSv13
func F_wolfSSL_connect_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_accept_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_accept_TLSv13
func F_wolfSSL_accept_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_wc_AesSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AesSetKey
func F_wc_AesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_AesSetKeyLocal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesSetKeyLocal
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_AesCbcEncrypt
func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesInit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesInit
func F_wc_AesInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_AesFree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesFree
func F_wc_AesFree(m *base.Module, l0 int32)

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

//go:linkname F_wc_CheckPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_CheckPrivateKey
func F_wc_CheckPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetFormattedTime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetFormattedTime_ex
func F_GetFormattedTime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DecodeCertInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DecodeCertInternal
func F_DecodeCertInternal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ConfirmSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ConfirmSignature
func F_ConfirmSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_wolfssl_local_MatchBaseName github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_local_MatchBaseName
func F_wolfssl_local_MatchBaseName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_PermittedListOk github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_PermittedListOk
func F_PermittedListOk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_CertGetPubKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CertGetPubKey
func F_wc_CertGetPubKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_SetNameEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetNameEx
func F_SetNameEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AddSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AddSignature
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MakeSignature
func F_MakeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_StoreECC_DSA_Sig github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_StoreECC_DSA_Sig
func F_StoreECC_DSA_Sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_eccToPKCS8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_eccToPKCS8
func F_eccToPKCS8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_MatchUriNameConstraint github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MatchUriNameConstraint
func F_MatchUriNameConstraint(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DoBase64_Encode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_DoBase64_Encode
func F_DoBase64_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Des_SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des_SetKey
func F_wc_Des_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_wc_Des3Init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Des3Init
func F_wc_Des3Init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pow github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pow
func F_pow(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F_wc_InitDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitDhKey
func F_wc_InitDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_FreeDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_FreeDhKey
func F_wc_FreeDhKey(m *base.Module, l0 int32) int32

//go:linkname F__ffc_validate_public_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ffc_validate_public_key
func F__ffc_validate_public_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_DhGenerateKeyPair github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_DhGenerateKeyPair
func F_wc_DhGenerateKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_shared_secret_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_shared_secret_ex
func F_wc_ecc_shared_secret_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_sign_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_sign_hash
func F_wc_ecc_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_check_key
func F_wc_ecc_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_import_x963_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_import_x963_ex2
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_import_public github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_import_public
func F_wc_ed25519_import_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fe_sq github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fe_sq
func F_fe_sq(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fe_add
func F_fe_add(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fe_sub
func F_fe_sub(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_copy
func F_fe_copy(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_sq2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_fe_sq2
func F_fe_sq2(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_isnegative github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fe_isnegative
func F_fe_isnegative(m *base.Module, l0 int32) int32

//go:linkname F_sc_reduce github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sc_reduce
func F_sc_reduce(m *base.Module, l0 int32)

//go:linkname F_sc_muladd github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sc_muladd
func F_sc_muladd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_ge_select github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ge_select
func F_ge_select(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F_wc_HmacInit github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacInit
func F_wc_HmacInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HKDF_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HKDF_ex
func F_wc_HKDF_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_LoggingInit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_LoggingInit
func F_wc_LoggingInit(m *base.Module) int32

//go:linkname F_wc_ERR_remove_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ERR_remove_state
func F_wc_ERR_remove_state(m *base.Module) int32

//go:linkname F_wc_PeekErrorNodeLineData github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PeekErrorNodeLineData
func F_wc_PeekErrorNodeLineData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_i2d_PKCS12 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_i2d_PKCS12
func F_wc_i2d_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PKCS12_PBKDF_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_PKCS12_PBKDF_ex
func F_wc_PKCS12_PBKDF_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_Hash_df github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Hash_df
func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_HealthTest_ex_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RNG_HealthTest_ex_internal
func F_wc_RNG_HealthTest_ex_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_RsaEncryptSize github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_RsaEncryptSize
func F_wc_RsaEncryptSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_RsaPublicEncrypt_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaPublicEncrypt_ex
func F_wc_RsaPublicEncrypt_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_RsaPrivateDecryptInline github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_RsaPrivateDecryptInline
func F_wc_RsaPrivateDecryptInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_RsaPrivateDecrypt_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_RsaPrivateDecrypt_ex
func F_wc_RsaPrivateDecrypt_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_RsaSSL_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_Sign
func F_wc_RsaSSL_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaPSS_Sign_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaPSS_Sign_ex
func F_wc_RsaPSS_Sign_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_InitSha_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha_ex
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha
func F_wc_InitSha(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha256_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitSha256_ex
func F_wc_InitSha256_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha256Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha256Update
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_wc_InitSha512_224_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_InitSha512_224_ex
func F_wc_InitSha512_224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitSha512_256_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha512_256_ex
func F_wc_InitSha512_256_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Update
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Final
func F_wc_Sha512Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Sha512Final
func F_Sha512Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512Free
func F_wc_Sha512Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha512Transform github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Transform
func F_wc_Sha512Transform(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha384_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitSha384_ex
func F_wc_InitSha384_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512_224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha512_224Final
func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512_224Free
func F_wc_Sha512_224Free(m *base.Module, l0 int32)

//go:linkname F_wc_Poly1305SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Poly1305SetKey
func F_wc_Poly1305SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Poly1305Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Poly1305Final
func F_wc_Poly1305Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305_EncodeSizes github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Poly1305_EncodeSizes
func F_wc_Poly1305_EncodeSizes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_SetIV github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Chacha_SetIV
func F_wc_Chacha_SetIV(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Chacha_SetKey
func F_wc_Chacha_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ReadDirFirst github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ReadDirFirst
func F_wc_ReadDirFirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ReadDirNext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ReadDirNext
func F_wc_ReadDirNext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_strlcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_strlcpy
func F_wc_strlcpy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_HashGetDigestSize github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashGetDigestSize
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Hash_ex
func F_wc_Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Tls13_HKDF_Extract_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Tls13_HKDF_Extract_ex
func F_wc_Tls13_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_sp_init_multi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_init_multi
func F_sp_init_multi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_clear
func F_sp_clear(m *base.Module, l0 int32)

//go:linkname F_sp_forcezero github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_forcezero
func F_sp_forcezero(m *base.Module, l0 int32)

//go:linkname F_sp_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_copy
func F_sp_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_cmp
func F_sp_cmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_count_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_count_bits
func F_sp_count_bits(m *base.Module, l0 int32) int32

//go:linkname F_sp_leading_bit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_leading_bit
func F_sp_leading_bit(m *base.Module, l0 int32) int32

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

//go:linkname F_sp_submod github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_submod
func F_sp_submod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_submod_ct github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__sp_submod_ct
func F__sp_submod_ct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_mod
func F_sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_mul
func F_sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mul
func F__sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_sqr
func F__sp_sqr(m *base.Module, l0 int32, l1 int32)

//go:linkname F__sp_mont_red github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_mont_red
func F__sp_mont_red(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_sqr
func F_sp_sqr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_to_unsigned_bin_len_ct github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_to_unsigned_bin_len_ct
func F_sp_to_unsigned_bin_len_ct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_rand_prime github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_rand_prime
func F_sp_rand_prime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_prime_is_prime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_prime_is_prime_ex
func F_sp_prime_is_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_sp_3072_sqr_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_3072_sqr_112
func F_sp_3072_sqr_112(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_3072_mod_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_mod_112
func F_sp_3072_mod_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_mul_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_3072_mul_112
func F_sp_3072_mul_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_mont_reduce_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_mont_reduce_112
func F_sp_3072_mont_reduce_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_3072_add_56
func F_sp_3072_add_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_3072_norm_56
func F_sp_3072_norm_56(m *base.Module, l0 int32)

//go:linkname F_sp_3072_add_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_add_112
func F_sp_3072_add_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_224 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_norm_224
func F_sp_3072_norm_224(m *base.Module, l0 int32)

//go:linkname F_sp_3072_mul_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mul_56
func F_sp_3072_mul_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_28 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_add_28
func F_sp_3072_add_28(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_14 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_add_14
func F_sp_3072_add_14(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_sqr_14 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_sqr_14
func F_sp_3072_sqr_14(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_3072_sub_28 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_sub_28
func F_sp_3072_sub_28(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mysql_real_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mysql_real_connect
func F_mysql_real_connect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_bitmap_is_subset github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_bitmap_is_subset
func F_bitmap_is_subset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_read_keyname_chr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_read_keyname_chr
func F_json_read_keyname_chr(m *base.Module, l0 int32) int32

//go:linkname F_json_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_read_value
func F_json_read_value(m *base.Module, l0 int32) int32

//go:linkname F_json_scan_next github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_scan_next
func F_json_scan_next(m *base.Module, l0 int32) int32

//go:linkname F_json_path_setup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_path_setup
func F_json_path_setup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_skip_to_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_skip_to_level
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_array_and_count github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_skip_array_and_count
func F_json_skip_array_and_count(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_find_path github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_find_path
func F_json_find_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_unescape github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_unescape
func F_json_unescape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_get_path_next github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_get_path_next
func F_json_get_path_next(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_skip_str_constant github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_skip_str_constant
func F_skip_str_constant(m *base.Module, l0 int32) int32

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

//go:linkname F_copy_typelib github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_copy_typelib
func F_copy_typelib(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getopt_double_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_double_limit_value
func F_getopt_double_limit_value(m *base.Module, l0 float64, l1 int32, l2 int32) float64

//go:linkname F_my_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_seek
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64

//go:linkname F_my_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_write
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_delete
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_open_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_open_cached_file
func F_open_cached_file(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pread
func F_my_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_my_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pwrite
func F_my_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_truncate_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_truncate_io_cache
func F_truncate_io_cache(m *base.Module, l0 int32)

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

//go:linkname F__my_b_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_write
func F__my_b_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__my_b_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_get
func F__my_b_get(m *base.Module, l0 int32) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_list_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_delete
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_init_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_init_tree
func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_reset_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_reset_tree
func F_reset_tree(m *base.Module, l0 int32)

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_search github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_search
func F_tree_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_key_cache_statistics github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_get_key_cache_statistics
func F_get_key_cache_statistics(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_search
func F__mi_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_kpointer
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__mi_rec_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_rec_pos
func F__mi_rec_pos(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__mi_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_get_last_key
func F__mi_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_queue_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_queue_insert
func F_queue_insert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_queue_remove github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_queue_remove
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__downheap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__downheap
func F__downheap(m *base.Module, l0 int32, l1 int32)

//go:linkname F_queue_fix github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_queue_fix
func F_queue_fix(m *base.Module, l0 int32)

//go:linkname F__mi_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_make_key
func F__mi_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_mi_check_unique github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_check_unique
func F_mi_check_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_mi_unique_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_unique_hash
func F_mi_unique_hash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_unique_comp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_unique_comp
func F_mi_unique_comp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_read_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_read_cache
func F__mi_read_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_delete_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_delete_dynamic_record_1
func F_delete_dynamic_record_1(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__mi_rec_check github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_check
func F__mi_rec_check(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__mi_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_rec_unpack
func F__mi_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_read_dynamic_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_read_dynamic_record
func F__mi_read_dynamic_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_ck_write
func F__mi_ck_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_insert
func F__mi_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F__mi_split_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_split_page
func F__mi_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_ck_delete
func F__mi_ck_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_underflow_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_underflow_1
func F_underflow_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__mi_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_ft_parse
func F__mi_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_ft_store github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_ft_store
func F__mi_ft_store(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__mi_ft_erase github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_ft_erase
func F__mi_ft_erase(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ft2_search_no_lock_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ft2_search_no_lock_1
func F__ft2_search_no_lock_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_is_stopword github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_is_stopword
func F_is_stopword(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ft_linearize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ft_linearize
func F_ft_linearize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ftparser_call_initializer
func F_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_lock_database
func F_mi_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_readinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_readinfo
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_mark_file_changed
func F__mi_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rtree_find_first github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_rtree_find_first
func F_rtree_find_first(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rkey
func F_mi_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_print_key
func F__mi_print_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_get_date github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_date
func F_get_date(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_b_filelength github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_b_filelength
func F_my_b_filelength(m *base.Module, l0 int32) int64

//go:linkname F_mi_rlast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rlast
func F_mi_rlast(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_chk_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_chk_key
func F_chk_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_update_state_info
func F_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_assign_to_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_assign_to_key_cache
func F_mi_assign_to_key_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_rnext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_rnext
func F_mi_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rfirst github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_rfirst
func F_mi_rfirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_killed_ptr
func F_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_check_print_info
func F_mi_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_check_print_warning
func F_mi_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__mi_report_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_report_crashed
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9ha_myisam4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9ha_myisam4infoEj
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param
func F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb
func F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_lf_dynarray_lvalue github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lf_dynarray_lvalue
func F_lf_dynarray_lvalue(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_pinbox_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_lf_pinbox_free
func F_lf_pinbox_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS
func F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E
func F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_lf_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_hash_search
func F_lf_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_trnman_new_trn github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_trnman_new_trn
func F_trnman_new_trn(m *base.Module, l0 int32) int32

//go:linkname F_make_lock_and_pin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_lock_and_pin
func F_make_lock_and_pin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_write_part github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pagecache_write_part
func F_pagecache_write_part(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32

//go:linkname F_flush_pagecache_blocks_with_filter github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pagecache_blocks_with_filter
func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_free_maria_share github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_free_maria_share
func F_free_maria_share(m *base.Module, l0 int32)

//go:linkname F_ma_control_file_write_and_force github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_control_file_write_and_force
func F_ma_control_file_write_and_force(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_set_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_set_page_bits
func F_set_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_write_keypage
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_dispose
func F__ma_dispose(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ma_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_search
func F__ma_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_search_next
func F__ma_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ck_delete
func F__ma_ck_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_log_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_log_delete
func F__ma_log_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_rtree_insert_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_rtree_insert_level
func F_maria_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_rtree_delete_req github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_rtree_delete_req
func F_maria_rtree_delete_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_read_block_record2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_read_block_record2
func F__ma_read_block_record2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_apply_redo_insert_row_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_apply_redo_insert_row_head_or_tail
func F__ma_apply_redo_insert_row_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_apply_redo_purge_row_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_apply_redo_purge_row_head_or_tail
func F__ma_apply_redo_purge_row_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_translog_scanner_init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_scanner_init
func F_translog_scanner_init(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_get_next_chunk github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_get_next_chunk
func F_translog_get_next_chunk(m *base.Module, l0 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_finish_page github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_translog_finish_page
func F_translog_finish_page(m *base.Module, l0 int32, l1 int32)

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_check_skipped_lsn github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_check_skipped_lsn
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_translog_sync_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_sync_files
func F_translog_sync_files(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_buffer_next github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_buffer_next
func F_translog_buffer_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_changed_now github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed_now
func F__ma_mark_file_changed_now(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_maria_scan_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_scan_init
func F_maria_scan_init(m *base.Module, l0 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pack
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_get_block_info
func F__ma_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_update_backward_delete_link_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_update_backward_delete_link_2
func F_update_backward_delete_link_2(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F_transid_get_packed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_transid_get_packed
func F_transid_get_packed(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ma_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_make_key
func F__ma_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_reset
func F_maria_reset(m *base.Module, l0 int32) int32

//go:linkname F_maria_status github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_status
func F_maria_status(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_print_error
func F__ma_print_error(m *base.Module, l0 int32)

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_maria_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_rkey
func F_maria_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_really_execute_checkpoint github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_really_execute_checkpoint
func F_really_execute_checkpoint(m *base.Module) int32

//go:linkname F_my_mkdir github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_mkdir
func F_my_mkdir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPtLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPtLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPtLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPfLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPfLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPfLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPeLb0EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPeLb0EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPeLb0EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_thr_timer_settime github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thr_timer_settime
func F_thr_timer_settime(m *base.Module, l0 int32, l1 int64)

//go:linkname F_thr_timer_end github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_thr_timer_end
func F_thr_timer_end(m *base.Module, l0 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__Z15set_current_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15set_current_thdP3THD
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN6StringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6StringD2Ev
func F__ZN6StringD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Sql_condition_itemsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sql_condition_itemsD2Ev
func F__ZN19Sql_condition_itemsD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL16create_spike_thdmb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16create_spike_thdmb
func F__ZL16create_spike_thdmb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj
func F__ZN8Protocol24send_result_set_metadataEP4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Protocol_binary5writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Protocol_binary5writeEv
func F__ZN15Protocol_binary5writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_poll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_poll
func F_poll(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_setsockopt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_setsockopt
func F_setsockopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_handle_ssl_io_error github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_handle_ssl_io_error
func F_handle_ssl_io_error(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_vio_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_vio_timeout
func F_vio_timeout(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_calc_days_in_year github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_calc_days_in_year
func F_calc_days_in_year(m *base.Module, l0 int32) int32

//go:linkname F_str_to_datetime_or_date_or_time_body github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_str_to_datetime_or_date_or_time_body
func F_str_to_datetime_or_date_or_time_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_calc_daynr github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_calc_daynr
func F_calc_daynr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_time_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_time_to_str
func F_my_time_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_number_to_time_only github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_time_only
func F_number_to_time_only(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mysql_server_init github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_server_init
func F_mysql_server_init(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mysql_server_end github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_server_end
func F_mysql_server_end(m *base.Module)

//go:linkname F_mysql_close github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mysql_close
func F_mysql_close(m *base.Module, l0 int32)

//go:linkname F_mysql_free_result github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_free_result
func F_mysql_free_result(m *base.Module, l0 int32)

//go:linkname F_unpack_fields github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_fields
func F_unpack_fields(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_cli_read_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_cli_read_rows
func F_cli_read_rows(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_select_db github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_select_db
func F_mysql_select_db(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mysql_real_query github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_real_query
func F_mysql_real_query(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_fetch_row github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_fetch_row
func F_mysql_fetch_row(m *base.Module, l0 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_double2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_double2decimal
func F_double2decimal(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F_bin2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_bin2decimal
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_decimal_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_decimal_bin_size
func F_decimal_bin_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_do_add github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_do_add
func F_do_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_do_div_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_do_div_mod
func F_do_div_mod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_
func F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field18make_sort_key_partEPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field18make_sort_key_partEPhj
func F__ZN5Field18make_sort_key_partEPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st
func F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_
func F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK5Field11set_warningEji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field11set_warningEji
func F__ZNK5Field11set_warningEji(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK5Field8set_noteEji github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK5Field8set_noteEji
func F__ZNK5Field8set_noteEji(m *base.Module, l0 int32)

//go:linkname F__ZN5Field15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field15make_send_fieldEP10Send_field
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Temporal9Warn_pushD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal9Warn_pushD2Ev
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Field_decimal8overflowEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Field_decimal8overflowEb
func F__ZN13Field_decimal8overflowEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE
func F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13Field_longstr24report_if_important_dataEPKcS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Field_longstr24report_if_important_dataEPKcS1_b
func F__ZN13Field_longstr24report_if_important_dataEPKcS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm
func F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t
func F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info
func F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK17Column_definition12check_lengthEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Column_definition12check_lengthEjj
func F__ZNK17Column_definition12check_lengthEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Column_definition33fix_attributes_temporal_with_timeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition33fix_attributes_temporal_with_timeEj
func F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition5checkEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition5checkEP3THD
func F__ZN17Column_definition5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Column_definition14set_compressedEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Column_definition14set_compressedEPKc
func F__ZN17Column_definition14set_compressedEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field17save_in_field_strEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field17save_in_field_strEPS_
func F__ZN5Field17save_in_field_strEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Field23get_identical_copy_funcEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK5Field23get_identical_copy_funcEv
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deflateInit_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateInit_
func F_deflateInit_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateEnd
func F_deflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_deflate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_deflate
func F_deflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateInit_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_inflateInit_
func F_inflateInit_(m *base.Module, l0 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__ZN9SORT_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9SORT_INFOD2Ev
func F__ZN9SORT_INFOD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj
func F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ha_partition4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition4infoEj
func F__ZN12ha_partition4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition22can_skip_merging_scansEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition22can_skip_merging_scansEv
func F__ZN12ha_partition22can_skip_merging_scansEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb
func F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition25handle_ordered_index_scanEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition25handle_ordered_index_scanEPhb
func F__ZN12ha_partition25handle_ordered_index_scanEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition7ft_initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition7ft_initEv
func F__ZN12ha_partition7ft_initEv(m *base.Module, l0 int32) int32

//go:linkname F_wild_compare github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wild_compare
func F_wild_compare(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21ha_default_handlertonP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21ha_default_handlertonP3THD
func F__Z21ha_default_handlertonP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z25ha_default_tmp_handlertonP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25ha_default_tmp_handlertonP3THD
func F__Z25ha_default_tmp_handlertonP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb
func F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12ha_checktypeP3THDP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12ha_checktypeP3THDP10handlertonb
func F__Z12ha_checktypeP3THDP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z29setup_transaction_participantPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z29setup_transaction_participantPv
func F__Z29setup_transaction_participantPv(m *base.Module, l0 int32) int32

//go:linkname F__Z19ha_close_connectionP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19ha_close_connectionP3THD
func F__Z19ha_close_connectionP3THD(m *base.Module, l0 int32)

//go:linkname F__Z13ha_end_backupv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ha_end_backupv
func F__Z13ha_end_backupv(m *base.Module)

//go:linkname F__Z17ha_rollback_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ha_rollback_transP3THDb
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_commit_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15ha_commit_transP3THDb
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc
func F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler16ha_external_lockEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler16ha_external_lockEP3THDi
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler11ha_rnd_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler11ha_rnd_nextEPh
func F__ZN7handler11ha_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler10ha_rnd_posEPhS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7handler10ha_rnd_posEPhS0_
func F__ZN7handler10ha_rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_index_initEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler13ha_index_initEjb
func F__ZN7handler13ha_index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function
func F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler13ha_index_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler13ha_index_nextEPh
func F__ZN7handler13ha_index_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_index_next_sameEPhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler18ha_index_next_sameEPhPKhj
func F__ZN7handler18ha_index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler22ha_rnd_init_with_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler22ha_rnd_init_with_errorEb
func F__ZN7handler22ha_rnd_init_with_errorEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler25ha_release_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler25ha_release_auto_incrementEv
func F__ZN7handler25ha_release_auto_incrementEv(m *base.Module, l0 int32)

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keyPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18print_keydup_errorP5TABLEP6st_keyPKcm
func F__Z18print_keydup_errorP5TABLEP6st_keyPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keym github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18print_keydup_errorP5TABLEP6st_keym
func F__Z18print_keydup_errorP5TABLEP6st_keym(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7handler32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info
func F__ZN7handler32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb
func F__ZN7handler31ha_create_partitioning_metadataEPKcS1_16chf_create_flagsb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb
func F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN15st_ha_check_opt4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15st_ha_check_opt4initEv
func F__ZN15st_ha_check_opt4initEv(m *base.Module, l0 int32)

//go:linkname F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb
func F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler8ha_resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_resetEv
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18prepare_for_modifyEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18prepare_for_modifyEbb
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler12ha_write_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12ha_write_rowEPKh
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_delete_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler13ha_delete_rowEPKh
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler21ha_direct_delete_rowsEPy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler21ha_direct_delete_rowsEPy
func F__ZN7handler21ha_direct_delete_rowsEPy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db
func F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST
func F__ZN34Table_scope_and_contents_source_st17fix_create_fieldsEP3THDP10Alter_infoRK10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__pcre2_strncmp_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__pcre2_strncmp_8
func F__pcre2_strncmp_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__pcre2_compile_process_capture_list github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__pcre2_compile_process_capture_list
func F__pcre2_compile_process_capture_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__pcre2_compile_class_not_nested_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__pcre2_compile_class_not_nested_8
func F__pcre2_compile_class_not_nested_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_compile_class_binary_tight github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compile_class_binary_tight
func F_compile_class_binary_tight(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_fold_binary github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fold_binary
func F_fold_binary(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_init_dynamic_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_init_dynamic_string
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_dynstr_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dynstr_realloc
func F_dynstr_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynstr_append_mem github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dynstr_append_mem
func F_dynstr_append_mem(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_dynstr_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynstr_free
func F_dynstr_free(m *base.Module, l0 int32)

//go:linkname F_dynamic_column_create_many_internal_fmt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_dynamic_column_create_many_internal_fmt
func F_dynamic_column_create_many_internal_fmt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_dynamic_column_get_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_dynamic_column_get_value
func F_dynamic_column_get_value(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynamic_column_decimal_read github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_dynamic_column_decimal_read
func F_dynamic_column_decimal_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_
func F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Arg_comparatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Arg_comparatorD2Ev
func F__ZN14Arg_comparatorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_in_optimizer8fix_leftEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_in_optimizer8fix_leftEP3THD
func F__ZN17Item_in_optimizer8fix_leftEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string
func F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj
func F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_func_in13fix_in_vectorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_in13fix_in_vectorEv
func F__ZN12Item_func_in13fix_in_vectorEv(m *base.Module, l0 int32)

//go:linkname F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD
func F__ZN12Item_func_in31value_list_convert_const_to_intEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_cond10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_cond10fix_fieldsEP3THDPP4Item
func F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21Regexp_processor_pcre7cleanupEv
func F__ZN21Regexp_processor_pcre7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEP4Itemij github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Regexp_processor_pcre4execEP4Itemij
func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_equal5mergeEP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_equal5mergeEP3THDPS_
func F__ZN10Item_equal5mergeEP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Item_equal16merge_with_checkEP3THDPS_b github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_equal16merge_with_checkEP3THDPS_b
func F__ZN10Item_equal16merge_with_checkEP3THDPS_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item7val_strEP6StringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item7val_strEP6StringS1_PK15charset_info_st
func F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item19val_string_from_intEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item19val_string_from_intEP6String
func F__ZN4Item19val_string_from_intEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item21val_decimal_from_realEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item21val_decimal_from_realEP10my_decimal
func F__ZN4Item21val_decimal_from_realEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4Item11print_valueEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item11print_valueEP6String
func F__ZN4Item11print_valueEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4Item10check_colsEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item10check_colsEj
func F__ZN4Item10check_colsEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item29check_type_can_return_decimalERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item29check_type_can_return_decimalERK25st_mysql_const_lex_string
func F__ZNK4Item29check_type_can_return_decimalERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item20set_name_no_truncateEP3THDPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item20set_name_no_truncateEP3THDPKcjPK15charset_info_st
func F__ZN4Item20set_name_no_truncateEP3THDPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item24check_well_formed_resultEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item24check_well_formed_resultEP6Stringb
func F__ZN4Item24check_well_formed_resultEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t
func F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item18get_date_from_realEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item18get_date_from_realEP3THDP13st_mysql_time11date_mode_t
func F__ZN4Item18get_date_from_realEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t
func F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item25save_in_field_no_warningsEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item25save_in_field_no_warningsEP5Fieldb
func F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name
func F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Item_ident5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_ident5printEP6String15enum_query_type
func F__ZN10Item_ident5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_uintC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_uintC2EP3THDPKcm
func F__ZN9Item_uintC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_
func F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_param5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param5resetEv
func F__ZN10Item_param5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN10Item_param17convert_str_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_param17convert_str_valueEP3THD
func F__ZN10Item_param17convert_str_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_field15fix_outer_fieldEP3THDPP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_field15fix_outer_fieldEP3THDPP5FieldPP4Item
func F__ZN10Item_field15fix_outer_fieldEP3THDPP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root
func F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_floatC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_floatC2EP3THDPKcm
func F__ZN10Item_floatC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_bin_stringC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Item_bin_stringC2EP3THDPKcm
func F__ZN15Item_bin_stringC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_join_operator_plus17make_as_item_listEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_join_operator_plus17make_as_item_listEP3THD
func F__ZN23Item_join_operator_plus17make_as_item_listEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info
func F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler
func F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_crc32c github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_crc32c
func F_my_crc32c(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_hybrid_funcC2EP3THDP4ItemS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_hybrid_funcC2EP3THDP4ItemS3_S3_
func F__ZN16Item_hybrid_funcC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25create_func_dyncol_createP3THDR4ListI21st_dyncall_create_defE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25create_func_dyncol_createP3THDR4ListI21st_dyncall_create_defE
func F__Z25create_func_dyncol_createP3THDR4ListI21st_dyncall_create_defE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22create_func_dyncol_addP3THDP4ItemR4ListI21st_dyncall_create_defE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22create_func_dyncol_addP3THDP4ItemR4ListI21st_dyncall_create_defE
func F__Z22create_func_dyncol_addP3THDP4ItemR4ListI21st_dyncall_create_defE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25create_func_dyncol_deleteP3THDP4ItemR4ListIS1_E github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25create_func_dyncol_deleteP3THDP4ItemR4ListIS1_E
func F__Z25create_func_dyncol_deleteP3THDP4ItemR4ListIS1_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22create_func_dyncol_getP3THDP4ItemS2_PK12Type_handlerRK21Lex_length_and_dec_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22create_func_dyncol_getP3THDP4ItemS2_PK12Type_handlerRK21Lex_length_and_dec_stPK15charset_info_st
func F__Z22create_func_dyncol_getP3THDP4ItemS2_PK12Type_handlerRK21Lex_length_and_dec_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE
func F__ZN21Item_func_case_simpleC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___cos github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cos
func F___cos(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F___rem_pio2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___rem_pio2
func F___rem_pio2(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F___sin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___sin
func F___sin(m *base.Module, l0 float64, l1 float64, l2 int32) float64

//go:linkname F__ZN9Item_args15alloc_argumentsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Item_args15alloc_argumentsEP3THDj
func F__ZN9Item_args15alloc_argumentsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_intEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func35check_argument_types_can_return_intEjj
func F__ZNK9Item_func35check_argument_types_can_return_intEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func15quick_fix_fieldEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func15quick_fix_fieldEv
func F__ZN9Item_func15quick_fix_fieldEv(m *base.Module, l0 int32)

//go:linkname F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv
func F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_func5printEP6String15enum_query_type
func F__ZN9Item_func5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv
func F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Item_func_min_max14val_int_nativeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_func_min_max14val_int_nativeEv
func F__ZN17Item_func_min_max14val_int_nativeEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN22Item_func_set_user_var10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var10fix_fieldsEP3THDPP4Item
func F__ZN22Item_func_set_user_var10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK14user_var_entry7val_strEPbP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK14user_var_entry7val_strEPbP6Stringj
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN22Item_func_set_user_var5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_set_user_var5checkEb
func F__ZN22Item_func_set_user_var5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_set_user_var6updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var6updateEv
func F__ZN22Item_func_set_user_var6updateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN15Item_func_match11init_searchEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_func_match11init_searchEP3THDb
func F__ZN15Item_func_match11init_searchEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_rownumC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Item_func_rownumC2EP3THD
func F__ZN16Item_func_rownumC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN27Item_func_spatial_operationD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN27Item_func_spatial_operationD2Ev
func F__ZN27Item_func_spatial_operationD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Item_func_buffer11Transporter8completeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Item_func_buffer11Transporter8completeEv
func F__ZN16Item_func_buffer11Transporter8completeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN24Item_func_spatial_relateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN24Item_func_spatial_relateD2Ev
func F__ZN24Item_func_spatial_relateD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Item_func_bufferD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_func_bufferD2Ev
func F__ZN16Item_func_bufferD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN24Item_func_pointonsurfaceD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN24Item_func_pointonsurfaceD2Ev
func F__ZN24Item_func_pointonsurfaceD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE
func F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_
func F__ZN14Item_bool_funcC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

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

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_get_floating_pointIdEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz
func F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEcT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEcT_PKc
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IdEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz
func F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__211__money_putIcE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_Ri github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211__money_putIcE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_Ri
func F__ZNSt3__211__money_putIcE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)

//go:linkname F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i
func F__ZNSt3__211__money_putIcE8__formatEPcRS2_S3_jPKcS5_RKNS_5ctypeIcEEbRKNS_10money_base7patternEccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESL_SL_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32)

//go:linkname F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev
func F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26locale7classicEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26locale7classicEv
func F__ZNSt3__26locale7classicEv(m *base.Module) int32

//go:linkname F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi
func F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26localeC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC2Ev
func F__ZNSt3__26localeC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeaSERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26localeaSERKS0_
func F__ZNSt3__26localeaSERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__26locale9has_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9has_facetERNS0_2idE
func F__ZNKSt3__26locale9has_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE
func F__ZNSt3__218__time_get_storageIwE4initERKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212ctype_bynameIwED1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212ctype_bynameIwED1Ev
func F__ZNSt3__212ctype_bynameIwED1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev
func F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F_md5crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_md5crypt
func F_md5crypt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_BF_crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_BF_crypt
func F_BF_crypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sha256crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sha256crypt
func F_sha256crypt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sha512crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sha512crypt
func F_sha512crypt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__crypt_extended_r_uut github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__crypt_extended_r_uut
func F__crypt_extended_r_uut(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_
func F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Item_str_func7val_intEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Item_str_func7val_intEv
func F__ZN13Item_str_func7val_intEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb
func F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_func_trim18fix_length_and_decEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_func_trim18fix_length_and_decEP3THD
func F__ZN14Item_func_trim18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE
func F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Item_func_pad18fix_length_and_decEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Item_func_pad18fix_length_and_decEP3THD
func F__ZN13Item_func_pad18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb
func F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc
func F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE
func F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsEENKUljNSB_IcEEE_clEjSG_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsEENKUljNSB_IcEEE_clEjSG_
func F__ZZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsEENKUljNSB_IcEEE_clEjSG_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail15write_codepointILm2EcZNS1_5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SB_NS0_17basic_string_viewIS8_EERKNS0_12format_specsEE23bounded_output_iteratorEET1_SI_cj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail15write_codepointILm2EcZNS1_5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SB_NS0_17basic_string_viewIS8_EERKNS0_12format_specsEE23bounded_output_iteratorEET1_SI_cj
func F__ZN3fmt3v126detail15write_codepointILm2EcZNS1_5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SB_NS0_17basic_string_viewIS8_EERKNS0_12format_specsEE23bounded_output_iteratorEET1_SI_cj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_
func F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_
func F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_
func F__ZZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsEENKUlS4_E_clES4_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Item_sumC2EP3THDR4ListI4ItemE
func F__ZN8Item_sumC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE
func F__ZL43store_bit_fields_as_bigint_in_tempory_tableP4ListI4ItemE(m *base.Module, l0 int32)

//go:linkname F_dump_leaf_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_dump_leaf_key
func F_dump_leaf_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_
func F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root
func F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_group_concatD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Item_func_group_concatD2Ev
func F__ZN22Item_func_group_concatD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_func_collectC2EP3THDbP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_collectC2EP3THDbP4Item
func F__ZN17Item_func_collectC2EP3THDbP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19parse_format_stringPK6StringPtPjPK9MY_LOCALEbPS_P16PARSE_TYPE_FLAGS github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL19parse_format_stringPK6StringPtPjPK9MY_LOCALEbPS_P16PARSE_TYPE_FLAGS
func F__ZL19parse_format_stringPK6StringPtPjPK9MY_LOCALEbPS_P16PARSE_TYPE_FLAGS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_
func F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_func_to_date10get_formatEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_func_to_date10get_formatEv
func F__ZN17Item_func_to_date10get_formatEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string
func F__ZN17Item_func_to_date15parse_nls_paramEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24extract_oracle_date_timeP3THDPtPKcjPK15charset_info_stS6_P13st_mysql_timePK9MY_LOCALES3_16date_conv_mode_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL24extract_oracle_date_timeP3THDPtPKcjPK15charset_info_stS6_P13st_mysql_timePK9MY_LOCALES3_16date_conv_mode_tb
func F__ZL24extract_oracle_date_timeP3THDPtPKcjPK15charset_info_stS6_P13st_mysql_timePK9MY_LOCALES3_16date_conv_mode_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String
func F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_
func F__ZN19Item_func_to_number24raise_conversion_warningEP3THDRK6StringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_
func F__ZN19Item_func_to_number33copy_or_convert_to_mb1_maybe_selfEP6StringRKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE
func F__ZNK19Item_func_to_number22func_handler_by_formatEP3THDRKN6Parser4GoalERKS2_N21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc
func F__ZNK6Parser19raise_bad_format_atEP3THDN21Sql_state_errno_level18enum_warning_levelEPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_
func F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER2IS1_NS1_26Currency_with_postfix_signENS1_17Unsigned_currencyENS1_12Postfix_signEEENS_11TokenParserIS1_LN9Tokenizer7TokenIDE264EEENS_4AND2IS1_NS7_IS1_LS9_262EEENS_4OR3CIS1_NS2_IS1_NS1_32Currency0_tail_with_postfix_signENS1_16Approximate_tailES5_EESA_NSB_IS1_NS_4OR2CIS1_NS2_IS1_SF_NS1_12Decimal_tailENS1_4EEEEEEENSB_IS1_NSH_IS1_NS2_IS1_SI_NS1_7IntegerENS1_8FractionEEENSB_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESL_EENS1_15Integer_elementELS9_0ELm1EEENS_3OPTIS1_NSH_IS1_NS_13OR_CONTAINER3IS1_SM_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSM_34pDVCLU_signature_Opt_Fraction_bodyENSM_24pDV_Opt_Postfix_currencyEEEEEEES12_EENSU_IS1_NS7_IS1_LS9_265EEEEEEES17_EENSU_IS1_NS_11TokenChoiceIS1_NS_16TokenChoiceCond3IS1_LS9_83ELS9_256ELS9_258EEEEEEEEES1E_EEEENSB_IS1_NS0_IS1_NSV_IS1_S4_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENSB_IS1_NS7_IS1_LS9_263EEENSU_IS1_S19_EEEENSB_IS1_NSO_IS1_NSP_IS1_NS1_12LS_containerES1J_EENS1A_IS1_NS_16TokenChoiceCond2IS1_LS9_66ELS9_36EEEEELS9_0ELm1EEENSU_IS1_NSH_IS1_NSP_IS1_SF_S1K_EENSB_IS1_NS1_14Zeros_or_ninesES1N_EES12_EEEEEENSB_IS1_NS1A_IS1_NS1I_4CondEEENSU_IS1_NSH_IS1_NS2_IS1_NS1_20LFlagged_approximateES1J_S1K_EENSH_IS1_S1V_NSB_IS1_S1W_NSU_IS1_NSH_IS1_SK_NSB_IS1_NSH_IS1_SN_NSB_IS1_ST_NSU_IS1_NSB_IS1_NS1_22Fraction_pDV_signatureENSO_IS1_NSP_IS1_SQ_SX_EENS1_18Fractional_elementELS9_0ELm0EEEEEEEEENSM_3pDVEEES17_EES17_EEEEEES2C_EENSB_IS1_NS7_IS1_LS9_66EEENSU_IS1_S2I_EEEEEEEEEENS_4AND3IS1_S2C_S17_NSU_IS1_NS1A_IS1_NSY_4CondEEEEEEEEES1E_EENS1_31Postfix_specific_sign_signatureEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_
func F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_15Unsigned_formatENS1_17Unsigned_currencyENS1_9Format_TMEEENS2_IS1_NS_13OR_CONTAINER3IS1_S5_NS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE262EEENS0_IS1_NS2_IS1_NS3_IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENSD_IS1_NS2_IS1_NS3_IS1_SJ_NS1_7IntegerENS1_8FractionEEENSD_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESM_EENS1_15Integer_elementELSG_0ELm1EEENS0_IS1_NS2_IS1_NS8_IS1_SN_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSN_34pDVCLU_signature_Opt_Fraction_bodyENSN_24pDV_Opt_Postfix_currencyEEEEEEES11_EENS0_IS1_NSE_IS1_LSG_265EEEEEEES16_EEEEEENS_4OR4CIS1_SC_NSD_IS1_NSE_IS1_LSG_263EEES19_EENSD_IS1_NSP_IS1_NSQ_IS1_NS1_12LS_containerESA_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSG_66ELSG_36EEEEELSG_0ELm1EEENS0_IS1_NS2_IS1_NSQ_IS1_SI_SB_EENSD_IS1_NS1_14Zeros_or_ninesES19_EES11_EEEEEENSD_IS1_NS1G_IS1_NS9_4CondEEENS0_IS1_NS2_IS1_NS3_IS1_NS1_20LFlagged_approximateESA_SB_EENS2_IS1_S1L_NSD_IS1_S1M_NS0_IS1_NS2_IS1_SL_NSD_IS1_NS2_IS1_SO_NSD_IS1_SU_NS0_IS1_NSD_IS1_NS1_22Fraction_pDV_signatureENSP_IS1_NSQ_IS1_SR_SW_EENS1_18Fractional_elementELSG_0ELm0EEEEEEEEENSN_3pDVEEES16_EES16_EEEEEES22_EENSD_IS1_NSE_IS1_LSG_66EEENS0_IS1_S28_EEEEEEEEEENS_4AND3IS1_S22_S16_NS0_IS1_NS1G_IS1_NSX_4CondEEEEEEEEEEENS1G_IS1_NS_16TokenChoiceCond3IS1_LSG_259ELSG_260ELSG_261EEEEEEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser26Currency_with_postfix_sign13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st
func F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F_json_normalize github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_normalize
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14st_append_jsonP6StringPK15charset_info_stPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14st_append_jsonP6StringPK15charset_info_stPKhj
func F__Z14st_append_jsonP6StringPK15charset_info_stPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_
func F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb
func F__ZN19Json_path_extractor7extractEP11st_mem_rootP6StringP4ItemS5_PK15charset_info_stP25st_mem_root_dynamic_arrayPKcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi
func F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi
func F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_
func F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17append_json_valueP6StringP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17append_json_valueP6StringP4ItemS0_
func F__ZL17append_json_valueP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL16append_json_pathP6StringPK14st_json_path_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16append_json_pathP6StringPK14st_json_path_t
func F__ZL16append_json_pathP6StringPK14st_json_path_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL11create_hashP16st_json_engine_tP7st_hashRbP11st_mem_rootS5_S0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL11create_hashP16st_json_engine_tP7st_hashRbP11st_mem_rootS5_S0_P25st_mem_root_dynamic_array
func F__ZL11create_hashP16st_json_engine_tP7st_hashRbP11st_mem_rootS5_S0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z11key_restorePhPKhP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11key_restorePhPKhP6st_keyj
func F__Z11key_restorePhPKhP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15key_cmp_if_sameP5TABLEPKhjj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15key_cmp_if_sameP5TABLEPKhjj
func F__Z15key_cmp_if_sameP5TABLEPKhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10key_unpackP6StringP5TABLEP6st_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z10key_unpackP6StringP5TABLEP6st_key
func F__Z10key_unpackP6StringP5TABLEP6st_key(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11is_key_usedP5TABLEjPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11is_key_usedP5TABLEjPK9st_bitmap
func F__Z11is_key_usedP5TABLEjPK9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7key_cmpP16st_key_part_infoPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7key_cmpP16st_key_part_infoPKhj
func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized
func F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Global_read_lock23unlock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Global_read_lock23unlock_global_read_lockEP3THD
func F__ZN16Global_read_lock23unlock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18check_if_log_tablePK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18check_if_log_tablePK10TABLE_LIST
func F__Z18check_if_log_tablePK10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv
func F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18check_if_log_tablePK10TABLE_LISTbPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18check_if_log_tablePK10TABLE_LISTbPKc
func F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type
func F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache
func F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN15Query_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Query_log_eventD2Ev
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z13binlog_commitP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13binlog_commitP3THDbb
func F__Z13binlog_commitP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG5closeEj
func F__ZN13MYSQL_BIN_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb
func F__ZN13MYSQL_BIN_LOG18do_binlog_recoveryEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN27Binlog_checkpoint_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN27Binlog_checkpoint_log_eventD2Ev
func F__ZN27Binlog_checkpoint_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Gtid_list_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Gtid_list_log_eventD2Ev
func F__ZN19Gtid_list_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb
func F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN3THD23binlog_write_table_mapsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD23binlog_write_table_mapsEv
func F__ZN3THD23binlog_write_table_mapsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab
func F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32

//go:linkname F_compressBound github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compressBound
func F_compressBound(m *base.Module, l0 int32) int32

//go:linkname F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg
func F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Log_event10write_dataEP16Log_event_writerPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Log_event10write_dataEP16Log_event_writerPKcm
func F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN27Binlog_checkpoint_log_eventC2EPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN27Binlog_checkpoint_log_eventC2EPKcj
func F__ZN27Binlog_checkpoint_log_eventC2EPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer
func F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal9to_binaryEPhitj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10my_decimal9to_binaryEPhitj
func F__ZNK10my_decimal9to_binaryEPhitj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_
func F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_my_net_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_net_init
func F_my_net_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23net_allocate_new_packetP6st_netPvj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23net_allocate_new_packetP6st_netPvj
func F__Z23net_allocate_new_packetP6st_netPvj(m *base.Module, l0 int32) int32

//go:linkname F_net_end github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_net_end
func F_net_end(m *base.Module, l0 int32)

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_net_write_command github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_net_write_command
func F_net_write_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_net_read_packet github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_net_read_packet
func F_my_net_read_packet(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_net_set_read_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_set_read_timeout
func F_my_net_set_read_timeout(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_
func F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi
func F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10SQL_SELECT7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT7cleanupEv
func F__ZN10SQL_SELECT7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN10SQL_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECTD2Ev
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb
func F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18QUICK_RANGE_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18QUICK_RANGE_SELECTD2Ev
func F__ZN18QUICK_RANGE_SELECTD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Json_writer_object3addEPKcy
func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info
func F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN17Json_writer_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_writer_arrayD2Ev
func F__ZN17Json_writer_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Json_writer_arrayC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Json_writer_arrayC2EP3THDPKc
func F__ZN17Json_writer_arrayC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_objectC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_objectC2EP3THDPKc
func F__ZN18Json_writer_objectC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Json_writer_object3addEPKcd
func F__ZN18Json_writer_object3addEPKcd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE
func F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int32

//go:linkname F__ZL20imerge_list_and_treeP15RANGE_OPT_PARAMP4ListI10SEL_IMERGEEP8SEL_TREEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20imerge_list_and_treeP15RANGE_OPT_PARAMP4ListI10SEL_IMERGEEP8SEL_TREEb
func F__ZL20imerge_list_and_treeP15RANGE_OPT_PARAMP4ListI10SEL_IMERGEEP8SEL_TREEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z36calculate_cond_selectivity_for_tableP3THDP5TABLEPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z36calculate_cond_selectivity_for_tableP3THDP5TABLEPP4Item
func F__Z36calculate_cond_selectivity_for_tableP3THDP5TABLEPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_object3addIivEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Json_writer_object3addIivEERS_PKcT_
func F__ZN18Json_writer_object3addIivEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j
func F__Z14get_quick_keysP5PARAMP18QUICK_RANGE_SELECTP8KEY_PARTP7SEL_ARGPhjS7_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb
func F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18QUICK_RANGE_SELECT8cmp_nextEP11QUICK_RANGE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18QUICK_RANGE_SELECT8cmp_nextEP11QUICK_RANGE
func F__ZN18QUICK_RANGE_SELECT8cmp_nextEP11QUICK_RANGE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2
func F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6
func F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23trace_date_item_rewriteP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23trace_date_item_rewriteP3THDP4ItemS2_
func F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option
func F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Protocol13end_statementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol13end_statementEv
func F__ZN8Protocol13end_statementEv(m *base.Module, l0 int32)

//go:linkname F__ZN15Protocol_binary14store_longlongExb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Protocol_binary14store_longlongExb
func F__ZN15Protocol_binary14store_longlongExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb
func F__Z20init_read_record_idxP11READ_RECORDP3THDP5TABLEbjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcbd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20throw_bounds_warningP3THDPKcbd
func F__Z20throw_bounds_warningP3THDPKcbd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string
func F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb
func F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item
func F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN15Gis_read_stream17check_next_symbolEc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Gis_read_stream17check_next_symbolEc
func F__ZN15Gis_read_stream17check_next_symbolEc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Geometry10find_classEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Geometry10find_classEPKcm
func F__ZN8Geometry10find_classEPKcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry6as_wktEP6StringPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Geometry6as_wktEP6StringPPKc
func F__ZN8Geometry6as_wktEP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Gis_polygon13init_from_wktEP15Gis_read_streamP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Gis_polygon13init_from_wktEP15Gis_read_streamP6String
func F__ZN11Gis_polygon13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22sp_cache_enforce_limitP8sp_cachem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22sp_cache_enforce_limitP8sp_cachem
func F__Z22sp_cache_enforce_limitP8sp_cachem(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Sp_caches15sp_caches_clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sp_caches15sp_caches_clearEv
func F__ZN9Sp_caches15sp_caches_clearEv(m *base.Module, l0 int32)

//go:linkname F__ZL26open_proc_table_for_updateP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26open_proc_table_for_updateP3THD
func F__ZL26open_proc_table_for_updateP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD16sp_fix_func_itemEPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD16sp_fix_func_itemEPP4Item
func F__ZN3THD16sp_fix_func_itemEPP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path
func F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F__ZN7sp_head14set_body_startEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head14set_body_startEP3THDPKc
func F__ZN7sp_head14set_body_startEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head12set_stmt_endEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head12set_stmt_endEP3THDPKc
func F__ZN7sp_head12set_stmt_endEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head26is_not_allowed_in_functionEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head26is_not_allowed_in_functionEPKc
func F__ZN7sp_head26is_not_allowed_in_functionEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local
func F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head9reset_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head9reset_lexEP3THD
func F__ZN7sp_head9reset_lexEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label
func F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head9backpatchEP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head9backpatchEP8sp_label
func F__ZN7sp_head9backpatchEP8sp_label(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head20replace_instr_to_nopEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head20replace_instr_to_nopEP3THDj
func F__ZN7sp_head20replace_instr_to_nopEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head21check_unresolved_gotoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head21check_unresolved_gotoEv
func F__ZN7sp_head21check_unresolved_gotoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta
func F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head17do_cont_backpatchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7sp_head17do_cont_backpatchEv
func F__ZN7sp_head17do_cont_backpatchEv(m *base.Module, l0 int32)

//go:linkname F__ZN7sp_head14set_c_chisticsERK14st_sp_chistics github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head14set_c_chisticsERK14st_sp_chistics
func F__ZN7sp_head14set_c_chisticsERK14st_sp_chistics(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25check_show_routine_accessP3THDP7sp_headPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25check_show_routine_accessP3THDP7sp_headPb
func F__Z25check_show_routine_accessP3THDP7sp_headPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj
func F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head14spvar_fill_rowEP3THDP11sp_variableP19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head14spvar_fill_rowEP3THDP11sp_variableP19Row_definition_list
func F__ZN7sp_head14spvar_fill_rowEP3THDP11sp_variableP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_
func F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_string
func F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_
func F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string
func F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name
func F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E
func F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb
func F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string
func F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext23check_duplicate_handlerEPK18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext23check_duplicate_handlerEPK18sp_condition_value
func F__ZNK11sp_pcontext23check_duplicate_handlerEPK18sp_condition_value(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj
func F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition
func F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9sp_cursor5closeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9sp_cursor5closeEP3THD
func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontext12set_variableEP3THDjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11sp_rcontext12set_variableEP3THDjPP4Item
func F__ZN11sp_rcontext12set_variableEP3THDjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item
func F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16acl_authenticateP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16acl_authenticateP3THDj
func F__Z16acl_authenticateP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi
func F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Locked_tables_list13reopen_tablesEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list13reopen_tablesEP3THDb
func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18close_thread_tableP3THDPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18close_thread_tableP3THDPP5TABLE
func F__Z18close_thread_tableP3THDPP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z12unique_tableP3THDP10TABLE_LISTS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12unique_tableP3THDP10TABLE_LISTS2_j
func F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket
func F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE
func F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z29open_and_lock_internal_tablesP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29open_and_lock_internal_tablesP5TABLEb
func F__Z29open_and_lock_internal_tablesP5TABLEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy
func F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb
func F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej
func F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z10setup_wildP3THDP10TABLE_LISTR4ListI4ItemEPS5_P13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10setup_wildP3THDP10TABLE_LISTR4ListI4ItemEPS5_P13st_select_lexb
func F__Z10setup_wildP3THDP10TABLE_LISTR4ListI4ItemEPS5_P13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb
func F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z10wrap_identP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10wrap_identP3THDPP4Item
func F__Z10wrap_identP3THDPP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E
func F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL32not_null_fields_have_null_valuesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL32not_null_fields_have_null_valuesP5TABLE
func F__ZL32not_null_fields_have_null_valuesP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z18close_mysql_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18close_mysql_tablesP3THD
func F__Z18close_mysql_tablesP3THD(m *base.Module, l0 int32)

//go:linkname F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup
func F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15close_log_tableP3THDP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15close_log_tableP3THDP18Open_tables_backup
func F__Z15close_log_tableP3THDP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28dynamic_column_error_message23enum_dyncol_func_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dynamic_column_error_message23enum_dyncol_func_result
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE12hlindex_openEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE12hlindex_openEj
func F__ZN5TABLE12hlindex_openEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache4lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache4lockEP3THD
func F__ZN11Query_cache4lockEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache16invalidate_tableEP3THDPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache16invalidate_tableEP3THDPhm
func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache14allocate_blockEmcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache14allocate_blockEmcm
func F__ZN11Query_cache14allocate_blockEmcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselect5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_subselect5printEP6String15enum_query_type
func F__ZN14Item_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex
func F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Item_subselectD2Ev
func F__ZN14Item_subselectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN24Item_singlerow_subselect5storeEjP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN24Item_singlerow_subselect5storeEjP4Item
func F__ZN24Item_singlerow_subselect5storeEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex
func F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_sum_minC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_sum_minC2EP3THDP4Item
func F__ZN12Item_sum_minC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_maxC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_sum_maxC2EP3THDP4Item
func F__ZN12Item_sum_maxC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_isnullC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Item_func_isnullC2EP3THDP4Item
func F__ZN16Item_func_isnullC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN
func F__ZN17Item_in_subselect24create_in_to_exists_condEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN
func F__ZN17Item_in_subselect24inject_in_to_exists_condEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_rowC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Item_rowC2EP3THDR4ListI4ItemE
func F__ZN8Item_rowC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object17add_select_numberEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object17add_select_numberEj
func F__ZN18Json_writer_object17add_select_numberEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Item_func_isnotnullC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Item_func_isnotnullC2EP3THDP4Item
func F__ZN19Item_func_isnotnullC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK13Key_part_spec18check_key_for_blobEPK7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK13Key_part_spec18check_key_for_blobEPK7handler
func F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thd_calloc
func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD18notify_shared_lockEP17MDL_context_ownerbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD18notify_shared_lockEP17MDL_context_ownerbb
func F__ZN3THD18notify_shared_lockEP17MDL_context_ownerbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena10free_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_arena10free_itemsEv
func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_
func F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm
func F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD25make_string_literal_ncharERK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD25make_string_literal_ncharERK27Lex_string_with_metadata_st
func F__ZN3THD25make_string_literal_ncharERK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Item_change_list35check_and_register_item_tree_changeEPP4ItemS2_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list35check_and_register_item_tree_changeEPP4ItemS2_P11st_mem_root
func F__ZN16Item_change_list35check_and_register_item_tree_changeEPP4ItemS2_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache
func F__ZL11create_fileP3THDPcP12sql_exchangeP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_
func F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22destroy_background_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22destroy_background_thdP3THD
func F__Z22destroy_background_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3THD44charset_collation_context_create_table_in_dbEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD44charset_collation_context_create_table_in_dbEPKc
func F__ZN3THD44charset_collation_context_create_table_in_dbEPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11make_stringP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11make_stringP3THDPKcS2_
func F__Z11make_stringP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z8cdestroyP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8cdestroyP18Server_side_cursor
func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32)

//go:linkname F__Z11load_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11load_db_optP3THDPKcP23Schema_specification_st
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb
func F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL12write_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12write_db_optP3THDPKcP23Schema_specification_st
func F__ZL12write_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8my_rmdirPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL8my_rmdirPKc
func F__ZL8my_rmdirPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc
func F__Z18mysql_rm_arc_filesP3THDP9st_my_dirPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Sql_condition24set_builtin_message_textEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Sql_condition24set_builtin_message_textEPKc
func F__ZN13Sql_condition24set_builtin_message_textEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN16Diagnostics_area16set_error_statusEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area16set_error_statusEj
func F__ZN16Diagnostics_area16set_error_statusEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12Warning_info12push_warningEP3THDPK13Sql_condition github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_info12push_warningEP3THDPK13Sql_condition
func F__ZN12Warning_info12push_warningEP3THDPK13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm
func F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj
func F__Z21convert_error_messagePcmPK15charset_info_stPKcmS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z17is_sqlstate_validPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17is_sqlstate_validPK25st_mysql_const_lex_string
func F__Z17is_sqlstate_validPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZL20mysql_ha_close_tableP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20mysql_ha_close_tableP11SQL_HANDLER
func F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m *base.Module, l0 int32)

//go:linkname F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST
func F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Write_record24prepare_handle_duplicateEi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Write_record24prepare_handle_duplicateEi
func F__ZN12Write_record24prepare_handle_duplicateEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Write_record11on_ha_errorEi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Write_record11on_ha_errorEi
func F__ZN12Write_record11on_ha_errorEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t
func F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN3THD11parse_errorEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11parse_errorEjPKc
func F__ZN3THD11parse_errorEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11sp_expr_lex21case_stmt_action_exprEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11sp_expr_lex21case_stmt_action_exprEv
func F__ZN11sp_expr_lex21case_stmt_action_exprEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11sp_expr_lex21case_stmt_action_whenEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_expr_lex21case_stmt_action_whenEb
func F__ZN11sp_expr_lex21case_stmt_action_whenEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_
func F__ZN3LEX19set_trigger_new_rowEPK25st_mysql_const_lex_stringP4ItemRS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX22create_item_for_sp_varEPK16Lex_ident_cli_stP11sp_variable github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX22create_item_for_sp_varEPK16Lex_ident_cli_stP11sp_variable
func F__ZN3LEX22create_item_for_sp_varEPK16Lex_ident_cli_stP11sp_variable(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32handle_sql2003_note184_exceptionP3THDP4ItembS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z32handle_sql2003_note184_exceptionP3THDP4ItembS2_
func F__Z32handle_sql2003_note184_exceptionP3THDP4ItembS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24sp_create_assignment_lexP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z24sp_create_assignment_lexP3THDPKc
func F__Z24sp_create_assignment_lexP3THDPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX16main_select_pushEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16main_select_pushEb
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEXC2Ev
func F__ZN3LEXC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX5startEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX5startEP3THD
func F__ZN3LEX5startEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex11init_selectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex11init_selectEv
func F__ZN13st_select_lex11init_selectEv(m *base.Module, l0 int32)

//go:linkname F__Z26sp_create_assignment_instrP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26sp_create_assignment_instrP3THDbb
func F__Z26sp_create_assignment_instrP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit14set_nest_levelEi
func F__ZN18st_select_lex_unit14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX10pop_selectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX10pop_selectEv
func F__ZN3LEX10pop_selectEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX25check_main_unit_semanticsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX25check_main_unit_semanticsEv
func F__ZN3LEX25check_main_unit_semanticsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX15add_key_to_listEP25st_mysql_const_lex_stringN3Key7KeytypeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX15add_key_to_listEP25st_mysql_const_lex_stringN3Key7KeytypeEb
func F__ZN3LEX15add_key_to_listEP25st_mysql_const_lex_stringN3Key7KeytypeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3LEX14add_alter_listE25st_mysql_const_lex_stringP19Virtual_column_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX14add_alter_listE25st_mysql_const_lex_stringP19Virtual_column_infob
func F__ZN3LEX14add_alter_listE25st_mysql_const_lex_stringP19Virtual_column_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b
func F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX15init_last_fieldEP17Column_definitionPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX15init_last_fieldEP17Column_definitionPK25st_mysql_const_lex_string
func F__ZN3LEX15init_last_fieldEP17Column_definitionPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22add_virtual_expressionP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22add_virtual_expressionP3THDP4Item
func F__Z22add_virtual_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z7lex_endP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z7lex_endP3LEX
func F__Z7lex_endP3LEX(m *base.Module, l0 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN16Lex_input_stream9get_tokenEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Lex_input_stream9get_tokenEjj
func F__ZN16Lex_input_stream9get_tokenEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Lex_input_stream8get_textEP27Lex_string_with_metadata_stjii github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Lex_input_stream8get_textEP27Lex_string_with_metadata_stjii
func F__ZN16Lex_input_stream8get_textEP27Lex_string_with_metadata_stjii(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Lex_input_stream16scan_ident_startEP3THDP16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Lex_input_stream16scan_ident_startEP3THDP16Lex_ident_cli_st
func F__ZN16Lex_input_stream16scan_ident_startEP3THDP16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Lex_input_stream17scan_ident_commonEP3THDP16Lex_ident_cli_stNS_10Ident_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Lex_input_stream17scan_ident_commonEP3THDP16Lex_ident_cli_stNS_10Ident_modeE
func F__ZN16Lex_input_stream17scan_ident_commonEP3THDP16Lex_ident_cli_stNS_10Ident_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18st_select_lex_node12fast_excludeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18st_select_lex_node12fast_excludeEv
func F__ZN18st_select_lex_node12fast_excludeEv(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex12outer_selectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex12outer_selectEv
func F__ZN13st_select_lex12outer_selectEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex17add_order_to_listEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex17add_order_to_listEP3THDP4Itemb
func F__ZN13st_select_lex17add_order_to_listEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex18add_gorder_to_listEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex18add_gorder_to_listEP3THDP4Itemb
func F__ZN13st_select_lex18add_gorder_to_listEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex17add_group_to_listEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex17add_group_to_listEP3THDP4Itemb
func F__ZN13st_select_lex17add_group_to_listEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex18add_ftfunc_to_listEP3THDP15Item_func_match github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex18add_ftfunc_to_listEP3THDP15Item_func_match
func F__ZN13st_select_lex18add_ftfunc_to_listEP3THDP15Item_func_match(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex15setup_ref_arrayEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex15setup_ref_arrayEP3THDj
func F__ZN13st_select_lex15setup_ref_arrayEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit5printEP6String15enum_query_type
func F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list
func F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL30fix_prepare_info_in_table_listP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL30fix_prepare_info_in_table_listP3THDP10TABLE_LIST
func F__ZL30fix_prepare_info_in_table_listP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex19set_index_hint_typeE15index_hint_typeh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex19set_index_hint_typeE15index_hint_typeh
func F__ZN13st_select_lex19set_index_hint_typeE15index_hint_typeh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex17alloc_index_hintsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17alloc_index_hintsEP3THD
func F__ZN13st_select_lex17alloc_index_hintsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex14add_index_hintEP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14add_index_hintEP3THDPKcm
func F__ZN13st_select_lex14add_index_hintEP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex31optimize_unflattened_subqueriesEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex31optimize_unflattened_subqueriesEb
func F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex18update_used_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex18update_used_tablesEv
func F__ZN13st_select_lex18update_used_tablesEv(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex14handle_derivedEP3LEXj
func F__ZN13st_select_lex14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX25restore_set_statement_varEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25restore_set_statement_varEv
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK3LEX23is_partition_managementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK3LEX23is_partition_managementEv
func F__ZNK3LEX23is_partition_managementEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX12alloc_selectEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX12alloc_selectEb
func F__ZN3LEX12alloc_selectEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX11create_unitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX11create_unitEP13st_select_lex
func F__ZN3LEX11create_unitEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex13register_unitEP18st_select_lex_unitP23Name_resolution_context github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex13register_unitEP18st_select_lex_unitP23Name_resolution_context
func F__ZN13st_select_lex13register_unitEP18st_select_lex_unitP23Name_resolution_context(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX12push_contextEP23Name_resolution_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12push_contextEP23Name_resolution_context
func F__ZN3LEX12push_contextEP23Name_resolution_context(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX11pop_contextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX11pop_contextEv
func F__ZN3LEX11pop_contextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX13sp_param_initEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX13sp_param_initEP25st_mysql_const_lex_string
func F__ZN3LEX13sp_param_initEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX24sp_param_fill_definitionEP11sp_variableRK17Lex_field_type_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX24sp_param_fill_definitionEP11sp_variableRK17Lex_field_type_st
func F__ZN3LEX24sp_param_fill_definitionEP11sp_variableRK17Lex_field_type_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX33sp_param_set_default_and_finalizeEP11sp_variableP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX33sp_param_set_default_and_finalizeEP11sp_variableP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX33sp_param_set_default_and_finalizeEP11sp_variableP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list
func F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident
func F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string
func F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string
func F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX29sp_variable_declarations_initEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX29sp_variable_declarations_initEP3THDi
func F__ZN3LEX29sp_variable_declarations_initEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX33sp_variable_declarations_finalizeEP3THDiPK17Column_definitionP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX33sp_variable_declarations_finalizeEP3THDiPK17Column_definitionP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX33sp_variable_declarations_finalizeEP3THDiPK17Column_definitionP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX37sp_variable_declarations_row_finalizeEP3THDiP19Row_definition_listP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX37sp_variable_declarations_row_finalizeEP3THDiP19Row_definition_listP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX37sp_variable_declarations_row_finalizeEP3THDiP19Row_definition_listP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX41sp_variable_declarations_rowtype_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX41sp_variable_declarations_rowtype_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX41sp_variable_declarations_rowtype_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX42sp_variable_declarations_with_ref_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX42sp_variable_declarations_with_ref_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX42sp_variable_declarations_with_ref_finalizeEP3THDiP22Qualified_column_identP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor
func F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb
func F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD11parse_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD11parse_errorEv
func F__ZN3THD11parse_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st
func F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX14sp_open_cursorEP3THDPK25st_mysql_const_lex_stringP22List_sp_assignment_lexS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX14sp_open_cursorEP3THDPK25st_mysql_const_lex_stringP22List_sp_assignment_lexS6_
func F__ZN3LEX14sp_open_cursorEP3THDPK25st_mysql_const_lex_stringP22List_sp_assignment_lexS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex
func F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX21stmt_prepare_validateEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX21stmt_prepare_validateEPKc
func F__ZN3LEX21stmt_prepare_validateEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX27sp_handler_declaration_initEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX27sp_handler_declaration_initEP3THDi
func F__ZN3LEX27sp_handler_declaration_initEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi
func F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX26sp_block_init_package_bodyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX26sp_block_init_package_bodyEP3THD
func F__ZN3LEX26sp_block_init_package_bodyEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX21package_routine_startEP3THDPK10Sp_handlerRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX21package_routine_startEP3THDPK10Sp_handlerRK16Lex_ident_sys_st
func F__ZN3LEX21package_routine_startEP3THDPK10Sp_handlerRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type
func F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3LEX14get_sp_packageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3LEX14get_sp_packageEv
func F__ZNK3LEX14get_sp_packageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX26sp_body_finalize_procedureEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX26sp_body_finalize_procedureEP3THD
func F__ZN3LEX26sp_body_finalize_procedureEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX25sp_body_finalize_functionEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX25sp_body_finalize_functionEP3THD
func F__ZN3LEX25sp_body_finalize_functionEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX24sp_body_finalize_triggerEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX24sp_body_finalize_triggerEP3THD
func F__ZN3LEX24sp_body_finalize_triggerEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX22sp_body_finalize_eventEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX22sp_body_finalize_eventEP3THD
func F__ZN3LEX22sp_body_finalize_eventEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name
func F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX18sp_leave_statementEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX18sp_leave_statementEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX18sp_leave_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_goto_statementEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_goto_statementEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX17sp_goto_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_exit_statementEP3THDP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX17sp_exit_statementEP3THDP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX17sp_exit_statementEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17sp_exit_statementEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX17sp_exit_statementEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_
func F__ZN3LEX17sp_exit_statementEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX20sp_iterate_statementEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX20sp_iterate_statementEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX20sp_iterate_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX21sp_continue_statementEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX21sp_continue_statementEP3THD
func F__ZN3LEX21sp_continue_statementEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX21sp_continue_statementEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX21sp_continue_statementEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX21sp_continue_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_expr_lex26sp_continue_when_statementEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11sp_expr_lex26sp_continue_when_statementEP3THD
func F__ZN11sp_expr_lex26sp_continue_when_statementEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_expr_lex26sp_continue_when_statementEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11sp_expr_lex26sp_continue_when_statementEP3THDPK25st_mysql_const_lex_string
func F__ZN11sp_expr_lex26sp_continue_when_statementEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX30maybe_start_compound_statementEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX30maybe_start_compound_statementEP3THD
func F__ZN3LEX30maybe_start_compound_statementEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX18sp_push_loop_labelEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX18sp_push_loop_labelEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX18sp_push_loop_labelEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24sp_push_loop_empty_labelEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX24sp_push_loop_empty_labelEP3THD
func F__ZN3LEX24sp_push_loop_empty_labelEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17sp_pop_loop_labelEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_pop_loop_labelEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX17sp_pop_loop_labelEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX23sp_pop_loop_empty_labelEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX23sp_pop_loop_empty_labelEP3THD
func F__ZN3LEX23sp_pop_loop_empty_labelEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX27make_item_colon_ident_identEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX27make_item_colon_ident_identEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX27make_item_colon_ident_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX27make_item_plsql_cursor_attrEP3THDPK25st_mysql_const_lex_string19plsql_cursor_attr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX27make_item_plsql_cursor_attrEP3THDPK25st_mysql_const_lex_string19plsql_cursor_attr_t
func F__ZN3LEX27make_item_plsql_cursor_attrEP3THDPK25st_mysql_const_lex_string19plsql_cursor_attr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX16make_item_sysvarEP3THD13enum_var_typePK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX16make_item_sysvarEP3THD13enum_var_typePK25st_mysql_const_lex_stringS5_
func F__ZN3LEX16make_item_sysvarEP3THD13enum_var_typePK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX15add_placeholderEP3THDPK25st_mysql_const_lex_stringPKcS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX15add_placeholderEP3THDPK25st_mysql_const_lex_stringPKcS6_
func F__ZN3LEX15add_placeholderEP3THDPK25st_mysql_const_lex_stringPKcS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX20expr_has_placeholderEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20expr_has_placeholderEP4Item
func F__ZN3LEX20expr_has_placeholderEP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX20add_signal_statementEP3THDPK18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX20add_signal_statementEP3THDPK18sp_condition_value
func F__ZN3LEX20add_signal_statementEP3THDPK18sp_condition_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX22add_resignal_statementEP3THDPK18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX22add_resignal_statementEP3THDPK18sp_condition_value
func F__ZN3LEX22add_resignal_statementEP3THDPK18sp_condition_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX19create_item_functorEP3THDRK13Lex_ident_sysP4ListI4ItemES4_RK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX19create_item_functorEP3THDRK13Lex_ident_sysP4ListI4ItemES4_RK16Lex_ident_cli_st
func F__ZN3LEX19create_item_functorEP3THDRK13Lex_ident_sysP4ListI4ItemES4_RK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_stS4_
func F__ZN3LEX13create_outvarEP3THDRK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX29create_outvar_lvalue_functionEP3THDRK16Lex_ident_sys_stP4ItemRK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX29create_outvar_lvalue_functionEP3THDRK16Lex_ident_sys_stP4ItemRK13Lex_ident_sys
func F__ZN3LEX29create_outvar_lvalue_functionEP3THDRK16Lex_ident_sys_stP4ItemRK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident
func F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item
func F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12set_variableEPK16Lex_ident_sys_stP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX12set_variableEPK16Lex_ident_sys_stP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX12set_variableEPK16Lex_ident_sys_stP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item
func F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item
func F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14set_nest_levelEi
func F__ZN13st_select_lex14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27set_statement_var_if_existsP3THDPKcmy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27set_statement_var_if_existsP3THDPKcmy
func F__Z27set_statement_var_if_existsP3THDPKcmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN3LEX25sp_add_instr_fetch_cursorEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX25sp_add_instr_fetch_cursorEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX25sp_add_instr_fetch_cursorEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_add_agg_cfetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_add_agg_cfetchEv
func F__ZN3LEX17sp_add_agg_cfetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident
func F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX15add_create_viewEP3THD14DDL_options_stt14enum_view_suidP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX15add_create_viewEP3THD14DDL_options_stt14enum_view_suidP11Table_ident
func F__ZN3LEX15add_create_viewEP3THD14DDL_options_stt14enum_view_suidP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name
func F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name(m *base.Module) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX20call_statement_startEP3THDP7sp_name
func F__ZN3LEX20call_statement_startEP3THDP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX20create_package_startEP3THDPK10Sp_handlerPK7sp_name14DDL_options_stRK14st_sp_chistics github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX20create_package_startEP3THDPK10Sp_handlerPK7sp_name14DDL_options_stRK14st_sp_chistics
func F__ZN3LEX20create_package_startEP3THDPK10Sp_handlerPK7sp_name14DDL_options_stRK14st_sp_chistics(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX23create_package_finalizeEP3THDPK7sp_nameS4_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX23create_package_finalizeEP3THDPK7sp_nameS4_PKc
func F__ZN3LEX23create_package_finalizeEP3THDPK7sp_nameS4_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX22make_item_func_sysdateEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX22make_item_func_sysdateEP3THDj
func F__ZN3LEX22make_item_func_sysdateEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE
func F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD
func F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11Lex_trim_st26make_item_func_trim_oracleEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11Lex_trim_st26make_item_func_trim_oracleEP3THD
func F__ZNK11Lex_trim_st26make_item_func_trim_oracleEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX29make_item_func_or_method_callEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX29make_item_func_or_method_callEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemES4_
func F__ZN3LEX29make_item_func_or_method_callEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX27make_item_func_call_genericEP3THDP16Lex_ident_cli_stS3_S3_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27make_item_func_call_genericEP3THDP16Lex_ident_cli_stS3_S3_P4ListI4ItemE
func F__ZN3LEX27make_item_func_call_genericEP3THDP16Lex_ident_cli_stS3_S3_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX41make_item_func_call_native_or_parse_errorEP3THDR16Lex_ident_cli_stP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX41make_item_func_call_native_or_parse_errorEP3THDR16Lex_ident_cli_stP4ListI4ItemE
func F__ZN3LEX41make_item_func_call_native_or_parse_errorEP3THDR16Lex_ident_cli_stP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st
func F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st
func F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string
func F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX19part_values_currentEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19part_values_currentEP3THD
func F__ZN3LEX19part_values_currentEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX19part_values_historyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX19part_values_historyEP3THD
func F__ZN3LEX19part_values_historyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX38last_field_generated_always_as_row_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX38last_field_generated_always_as_row_endEv
func F__ZN3LEX38last_field_generated_always_as_row_endEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15Lex_select_lock6set_toEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Lex_select_lock6set_toEP13st_select_lex
func F__ZN15Lex_select_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit
func F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb
func F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb
func F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit
func F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX31push_select_for_ext_parens_tailEP18st_select_lex_unitb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX31push_select_for_ext_parens_tailEP18st_select_lex_unitb
func F__ZN3LEX31push_select_for_ext_parens_tailEP18st_select_lex_unitb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX44add_tail_to_query_expression_body_ext_parensEP18st_select_lex_unitP20Lex_order_limit_lockP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX44add_tail_to_query_expression_body_ext_parensEP18st_select_lex_unitP20Lex_order_limit_lockP13st_select_lex
func F__ZN3LEX44add_tail_to_query_expression_body_ext_parensEP18st_select_lex_unitP20Lex_order_limit_lockP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX16parsed_subselectEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX16parsed_subselectEP18st_select_lex_unit
func F__ZN3LEX16parsed_subselectEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX20parsed_insert_selectEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX20parsed_insert_selectEP13st_select_lex
func F__ZN3LEX20parsed_insert_selectEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX16parsed_TVC_startEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX16parsed_TVC_startEv
func F__ZN3LEX16parsed_TVC_startEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX14parsed_TVC_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX14parsed_TVC_endEv
func F__ZN3LEX14parsed_TVC_endEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX20parsed_derived_tableEP18st_select_lex_unitiP25st_mysql_const_lex_stringP4ListI13Lex_ident_sysE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX20parsed_derived_tableEP18st_select_lex_unitiP25st_mysql_const_lex_stringP4ListI13Lex_ident_sysE
func F__ZN3LEX20parsed_derived_tableEP18st_select_lex_unitiP25st_mysql_const_lex_stringP4ListI13Lex_ident_sysE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX18parsed_create_viewEP18st_select_lex_uniti github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX18parsed_create_viewEP18st_select_lex_uniti
func F__ZN3LEX18parsed_create_viewEP18st_select_lex_uniti(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb
func F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex20save_item_list_namesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex20save_item_list_namesEP3THD
func F__ZN13st_select_lex20save_item_list_namesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st
func F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string
func F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item
func F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E
func F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX35stmt_alter_table_exchange_partitionEP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX35stmt_alter_table_exchange_partitionEP11Table_ident
func F__ZN3LEX35stmt_alter_table_exchange_partitionEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17stmt_purge_beforeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX17stmt_purge_beforeEP4Item
func F__ZN3LEX17stmt_purge_beforeEP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string
func F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX25stmt_alter_function_startEP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX25stmt_alter_function_startEP7sp_name
func F__ZN3LEX25stmt_alter_function_startEP7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX26stmt_alter_procedure_startEP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX26stmt_alter_procedure_startEP7sp_name
func F__ZN3LEX26stmt_alter_procedure_startEP7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX21init_spvar_definitionEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX21init_spvar_definitionEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX21init_spvar_definitionEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK16Lex_cast_type_st29create_typecast_item_or_errorEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK16Lex_cast_type_st29create_typecast_item_or_errorEP3THDP4Item
func F__ZNK16Lex_cast_type_st29create_typecast_item_or_errorEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Lex_length_and_dec_st3setEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21Lex_length_and_dec_st3setEPKcS1_
func F__ZN21Lex_length_and_dec_st3setEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX29set_field_type_udt_or_typedefEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX29set_field_type_udt_or_typedefEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_st
func F__ZN3LEX29set_field_type_udt_or_typedefEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX17set_cast_type_udtEP16Lex_cast_type_stRK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX17set_cast_type_udtEP16Lex_cast_type_stRK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN3LEX17set_cast_type_udtEP16Lex_cast_type_stRK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_expr_lex23sp_repeat_loop_finalizeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_expr_lex23sp_repeat_loop_finalizeEP3THD
func F__ZN11sp_expr_lex23sp_repeat_loop_finalizeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_expr_lex10sp_if_exprEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11sp_expr_lex10sp_if_exprEP3THD
func F__ZN11sp_expr_lex10sp_if_exprEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17stmt_signal_valueERK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX17stmt_signal_valueERK16Lex_ident_sys_st
func F__ZN3LEX17stmt_signal_valueERK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options
func F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX22add_column_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX22add_column_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options
func F__ZN3LEX22add_column_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX16stmt_grant_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16stmt_grant_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name11privilege_t
func F__ZN3LEX16stmt_grant_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN3LEX17stmt_revoke_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX17stmt_revoke_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name
func F__ZN3LEX17stmt_revoke_tableEP3THDP15Grant_privilegeRK21Lex_grant_object_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX13stmt_grant_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX13stmt_grant_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler11privilege_t
func F__ZN3LEX13stmt_grant_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__ZN3LEX14stmt_revoke_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX14stmt_revoke_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler
func F__ZN3LEX14stmt_revoke_spEP3THDP15Grant_privilegeRK21Lex_grant_object_nameRK10Sp_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX16stmt_grant_proxyEP3THDP8LEX_USER11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX16stmt_grant_proxyEP3THDP8LEX_USER11privilege_t
func F__ZN3LEX16stmt_grant_proxyEP3THDP8LEX_USER11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN3LEX17stmt_revoke_proxyEP3THDP8LEX_USER github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX17stmt_revoke_proxyEP3THDP8LEX_USER
func F__ZN3LEX17stmt_revoke_proxyEP3THDP8LEX_USER(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb
func F__ZN3LEX28sp_create_set_password_instrEP3THDP8LEX_USERP9USER_AUTHb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX9set_namesEPKcPK15charset_info_stRK25Lex_extended_collation_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX9set_namesEPKcPK15charset_info_stRK25Lex_extended_collation_stb
func F__ZN3LEX9set_namesEPKcPK15charset_info_stRK25Lex_extended_collation_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3LEX13map_data_typeERK16Lex_ident_sys_stP17Lex_field_type_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3LEX13map_data_typeERK16Lex_ident_sys_stP17Lex_field_type_st
func F__ZNK3LEX13map_data_typeERK16Lex_ident_sys_stP17Lex_field_type_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX21parse_optimizer_hintsERK14Lex_comment_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX21parse_optimizer_hintsERK14Lex_comment_st
func F__ZN3LEX21parse_optimizer_hintsERK14Lex_comment_st(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX44handle_parsed_optimizer_hints_in_last_selectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX44handle_parsed_optimizer_hints_in_last_selectEv
func F__ZN3LEX44handle_parsed_optimizer_hints_in_last_selectEv(m *base.Module, l0 int32)

//go:linkname F__Z23get_or_create_key_cachePKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23get_or_create_key_cachePKcm
func F__Z23get_or_create_key_cachePKcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29get_or_create_optimizer_costsPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z29get_or_create_optimizer_costsPKcm
func F__Z29get_or_create_optimizer_costsPKcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9base_list4copyEPKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9base_list4copyEPKS_P11st_mem_root
func F__ZN9base_list4copyEPKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_func_equalC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Item_func_equalC2EP3THDP4ItemS3_
func F__ZN15Item_func_equalC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Sql_cmd_check_table7executeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Sql_cmd_check_table7executeEP3THD
func F__ZN19Sql_cmd_check_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16dispatch_command19enum_server_commandP3THDPcjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16dispatch_command19enum_server_commandP3THDPcjb
func F__Z16dispatch_command19enum_server_commandP3THDPcjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD22reset_for_next_commandEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD22reset_for_next_commandEb
func F__ZN3THD22reset_for_next_commandEb(m *base.Module, l0 int32)

//go:linkname F__Z11alloc_queryP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11alloc_queryP3THDPKcm
func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21mysql_execute_commandP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21mysql_execute_commandP3THDb
func F__Z21mysql_execute_commandP3THDb(m *base.Module, l0 int32) int32

//go:linkname F__Z20prepare_schema_tableP3THDP3LEXP11Table_ident18enum_schema_tables github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20prepare_schema_tableP3THDP3LEXP11Table_ident18enum_schema_tables
func F__Z20prepare_schema_tableP3THDP3LEXP11Table_ident18enum_schema_tables(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL13do_execute_spP3THDP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL13do_execute_spP3THDP7sp_head
func F__ZL13do_execute_spP3THDP7sp_head(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18check_ident_lengthPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18check_ident_lengthPK25st_mysql_const_lex_string
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13my_yyoverflowPPsPP7YYSTYPEPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13my_yyoverflowPPsPP7YYSTYPEPm
func F__Z13my_yyoverflowPPsPP7YYSTYPEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string
func F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb
func F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16add_proc_to_listP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16add_proc_to_listP3THDP4Item
func F__Z16add_proc_to_listP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb
func F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16init_nested_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16init_nested_joinEP3THD
func F__ZN13st_select_lex16init_nested_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex15end_nested_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex15end_nested_joinEP3THD
func F__ZN13st_select_lex15end_nested_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex14nest_last_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14nest_last_joinEP3THD
func F__ZN13st_select_lex14nest_last_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b
func F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame
func F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame
func F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z32push_new_name_resolution_contextP3THDP10TABLE_LISTS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32push_new_name_resolution_contextP3THDP10TABLE_LISTS2_
func F__Z32push_new_name_resolution_contextP3THDP10TABLE_LISTS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14normalize_condP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14normalize_condP3THDP4Item
func F__Z14normalize_condP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11add_join_onP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11add_join_onP3THDP10TABLE_LISTP4Item
func F__Z11add_join_onP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string
func F__Z18append_file_to_dirP3THDPPKcPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24all_any_subquery_creatorP3THDP4ItemPFP12Comp_creatorbEbP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24all_any_subquery_creatorP3THDP4ItemPFP12Comp_creatorbEbP13st_select_lex
func F__Z24all_any_subquery_creatorP3THDP4ItemPFP12Comp_creatorbEbP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX
func F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX(m *base.Module, l0 int32) int32

//go:linkname F__Z46create_table_set_open_action_and_adjust_tablesP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z46create_table_set_open_action_and_adjust_tablesP3LEX
func F__Z46create_table_set_open_action_and_adjust_tablesP3LEX(m *base.Module, l0 int32)

//go:linkname F__Z21create_table_precheckP3THDP10TABLE_LISTS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_table_precheckP3THDP10TABLE_LISTS2_
func F__Z21create_table_precheckP3THDP10TABLE_LISTS2_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17negate_expressionP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17negate_expressionP3THDP4Item
func F__Z17negate_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb
func F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15check_host_nameP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15check_host_nameP25st_mysql_const_lex_string
func F__Z15check_host_nameP25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX29mark_first_table_as_insertingEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX29mark_first_table_as_insertingEv
func F__ZN3LEX29mark_first_table_as_insertingEv(m *base.Module, l0 int32)

//go:linkname F__Z22partition_key_modifiedP5TABLEPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22partition_key_modifiedP5TABLEPK9st_bitmap
func F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_
func F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi
func F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12find_sys_varP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12find_sys_varP3THDPKcmbb
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_
func F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN18Prepared_statement9reprepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Prepared_statement9reprepareEv
func F__ZN18Prepared_statement9reprepareEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor
func F__ZN18Prepared_statement7executeEP6StringbP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17proc_analyse_initP3THDP8st_orderP13select_resultR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17proc_analyse_initP3THDP8st_orderP13select_resultR4ListI4ItemE
func F__Z17proc_analyse_initP3THDP8st_orderP13select_resultR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL30unmark_live_on_expr_subqueriesP4JOINP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL30unmark_live_on_expr_subqueriesP4JOINP4ListI10TABLE_LISTE
func F__ZL30unmark_live_on_expr_subqueriesP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21check_func_dependencyP4JOINyP13List_iteratorI10TABLE_LISTEPS2_P4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL21check_func_dependencyP4JOINyP13List_iteratorI10TABLE_LISTEPS2_P4Item
func F__ZL21check_func_dependencyP4JOINyP13List_iteratorI10TABLE_LISTEPS2_P4Item(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z31estimate_post_group_cardinalityP4JOINd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z31estimate_post_group_cardinalityP4JOINd
func F__Z31estimate_post_group_cardinalityP4JOINd(m *base.Module, l0 int32, l1 float64) float64

//go:linkname F__ZN13st_join_table12preread_initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table12preread_initEv
func F__ZN13st_join_table12preread_initEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_join_table24build_range_rowid_filterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_join_table24build_range_rowid_filterEv
func F__ZN13st_join_table24build_range_rowid_filterEv(m *base.Module, l0 int32) int32

//go:linkname F__Z13handle_selectP3THDP3LEXP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13handle_selectP3THDP3LEXP13select_resulty
func F__Z13handle_selectP3THDP3LEXP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST
func F__ZN13st_select_lex18period_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST
func F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb
func F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL15test_if_subpartP8st_orderS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15test_if_subpartP8st_orderS0_
func F__ZL15test_if_subpartP8st_orderS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN14prepare_stage2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4JOIN14prepare_stage2Ev
func F__ZN4JOIN14prepare_stage2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb
func F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11setup_groupP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_groupP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderPbb
func F__Z11setup_groupP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderPbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb
func F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE
func F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order
func F__Z17calc_group_bufferP15TMP_TABLE_PARAMP8st_order(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM
func F__ZL19update_ref_and_keysP3THDP16st_dynamic_arrayP13st_join_tablejP4ItemyP13st_select_lexPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32

//go:linkname F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb
func F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL21join_read_const_tableP3THDP13st_join_tableP8POSITION github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL21join_read_const_tableP3THDP13st_join_tableP8POSITION
func F__ZL21join_read_const_tableP3THDP13st_join_tableP8POSITION(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby
func F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE
func F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24trace_table_dependenciesP3THDP13st_join_tablej github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24trace_table_dependenciesP3THDP13st_join_tablej
func F__ZL24trace_table_dependenciesP3THDP13st_join_tablej(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11choose_planP4JOINyP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11choose_planP4JOINyP10TABLE_LIST
func F__Z11choose_planP4JOINyP10TABLE_LIST(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z23mark_join_nest_as_constP4JOINP10TABLE_LISTPyPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23mark_join_nest_as_constP4JOINP10TABLE_LISTPyPj
func F__Z23mark_join_nest_as_constP4JOINP10TABLE_LISTPyPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7AGGR_OP17prepare_tmp_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7AGGR_OP17prepare_tmp_tableEv
func F__ZN7AGGR_OP17prepare_tmp_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__Z17create_sort_indexP3THDP4JOINP13st_join_tableP8Filesort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17create_sort_indexP3THDP4JOINP13st_join_tableP8Filesort
func F__Z17create_sort_indexP3THDP4JOINP13st_join_tableP8Filesort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11copy_fieldsP15TMP_TABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11copy_fieldsP15TMP_TABLE_PARAM
func F__Z11copy_fieldsP15TMP_TABLE_PARAM(m *base.Module, l0 int32)

//go:linkname F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy
func F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy(m *base.Module, l0 int32, l1 int64, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN10TABLE_LIST13is_active_sjmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_active_sjmEv
func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18error_if_full_joinP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18error_if_full_joinP4JOIN
func F__Z18error_if_full_joinP4JOIN(m *base.Module, l0 int32) int32

//go:linkname F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj
func F__ZN12st_table_ref27tmp_table_index_lookup_initEP3THDP6st_keyR13Item_iteratorbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Item_equal3addEP4ItemP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_equal3addEP4ItemP11st_mem_root
func F__ZN10Item_equal3addEP4ItemP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12Item_func_eqC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_eqC2EP3THDP4ItemS3_
func F__ZN12Item_func_eqC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_
func F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param
func F__ZN10Item_field32create_tmp_field_from_item_fieldEP11st_mem_rootP5TABLEP8Item_refPK15Tmp_field_param(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler
func F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE
func F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex5printEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex5printEP3THDP6String15enum_query_type
func F__ZN13st_select_lex5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4JOIN13change_resultEP13select_resultS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4JOIN13change_resultEP13select_resultS1_
func F__ZN4JOIN13change_resultEP13select_resultS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN10reoptimizeEP4ItemyPNS_15Join_plan_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4JOIN10reoptimizeEP4ItemyPNS_15Join_plan_stateE
func F__ZN4JOIN10reoptimizeEP4ItemyPNS_15Join_plan_stateE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy
func F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL48build_notnull_conds_for_inner_nest_of_outer_joinP4JOINP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL48build_notnull_conds_for_inner_nest_of_outer_joinP4JOINP10TABLE_LIST
func F__ZL48build_notnull_conds_for_inner_nest_of_outer_joinP4JOINP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL12servers_loadP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12servers_loadP3THDP10TABLE_LIST
func F__ZL12servers_loadP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name
func F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc
func F__ZL16append_directoryP3THDP6StringP25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb
func F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table
func F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27delete_statistics_for_tableP3THDPK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27delete_statistics_for_tableP3THDPK25st_mysql_const_lex_stringS3_
func F__Z27delete_statistics_for_tableP3THDPK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Binary_string10real_allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string10real_allocEm
func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String7set_intExbPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String7set_intExbPK15charset_info_st
func F__ZN6String7set_intExbPK15charset_info_st(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7set_hexEy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string7set_hexEy
func F__ZN13Binary_string7set_hexEy(m *base.Module, l0 int32, l1 int64) int32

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

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Binary_string4fillEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Binary_string4fillEmc
func F__ZN13Binary_string4fillEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string15append_longlongEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string15append_longlongEx
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19copy_if_not_allocedP6StringS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19copy_if_not_allocedP6StringS0_m
func F__Z19copy_if_not_allocedP6StringS0_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String23append_for_single_quoteEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String23append_for_single_quoteEPKcm
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21filename_to_tablenamePKcPcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21filename_to_tablenamePKcPcmb
func F__Z21filename_to_tablenamePKcPcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23error_if_mysql50_prefixPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23error_if_mysql50_prefixPKcj
func F__Z23error_if_mysql50_prefixPKcj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21tablename_to_filenamePKcPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21tablename_to_filenamePKcPcm
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i
func F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb
func F__Z23mysql_rm_table_no_locksP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringP16st_ddl_log_statebbbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes
func F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Column_definition19prepare_stage2_blobEP7handleryj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Column_definition19prepare_stage2_blobEP7handleryj
func F__ZN17Column_definition19prepare_stage2_blobEP7handleryj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj
func F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string
func F__Z22mysql_create_frm_imageP3THDP14HA_CREATE_INFOP10Alter_infoiPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST
func F__Z26mysql_create_table_no_lockP3THDP16st_ddl_log_stateS2_P22Table_specification_stP10Alter_infoPbiP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO
func F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z9deletefrmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z9deletefrmPKc
func F__Z9deletefrmPKc(m *base.Module, l0 int32)

//go:linkname F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx
func F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry
func F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32)

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL31ddl_log_increment_phase_no_lockj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL31ddl_log_increment_phase_no_lockj
func F__ZL31ddl_log_increment_phase_no_lockj(m *base.Module, l0 int32) int32

//go:linkname F__Z21ddl_log_execute_entryP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21ddl_log_execute_entryP3THDj
func F__Z21ddl_log_execute_entryP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16ddl_log_completeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ddl_log_completeP16st_ddl_log_state
func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z18ddl_log_update_xidP16st_ddl_log_statey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18ddl_log_update_xidP16st_ddl_log_statey
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z20ddl_log_create_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20ddl_log_create_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_b
func F__Z20ddl_log_create_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE
func F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__Z14compare_recordPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14compare_recordPK5TABLE
func F__Z14compare_recordPK5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb
func F__ZL31multi_update_check_table_accessP3THDP10TABLE_LISTyPb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb
func F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17check_key_in_viewP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17check_key_in_viewP3THDP10TABLE_LIST
func F__Z17check_key_in_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_function17reserve_op_bufferEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Gcalc_function17reserve_op_bufferEj
func F__ZN14Gcalc_function17reserve_op_bufferEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_function17repeat_expressionEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Gcalc_function17repeat_expressionEj
func F__ZN14Gcalc_function17repeat_expressionEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14Gcalc_function12alloc_statesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Gcalc_function12alloc_statesEv
func F__ZN14Gcalc_function12alloc_statesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator
func F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listC2ERKS_
func F__ZN14Gcalc_dyn_listC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listD2Ev
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN23Gcalc_shape_transporter12int_completeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN23Gcalc_shape_transporter12int_completeEv
func F__ZN23Gcalc_shape_transporter12int_completeEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator4stepEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Gcalc_scan_iterator4stepEv
func F__ZN19Gcalc_scan_iterator4stepEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK19Gcalc_scan_iterator5get_yEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK19Gcalc_scan_iterator5get_yEv
func F__ZNK19Gcalc_scan_iterator5get_yEv(m *base.Module, l0 int32) float64

//go:linkname F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb
func F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64

//go:linkname F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st
func F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b
func F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z14open_table_defP3THDP11TABLE_SHAREj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14open_table_defP3THDP11TABLE_SHAREj
func F__Z14open_table_defP3THDP11TABLE_SHAREj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m
func F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh
func F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb
func F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17check_column_nameRK11Lex_cstring github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17check_column_nameRK11Lex_cstring
func F__Z17check_column_nameRK11Lex_cstring(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST8calc_md5EPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST8calc_md5EPc
func F__ZN10TABLE_LIST8calc_md5EPc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10TABLE_LIST8get_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST8get_unitEv
func F__ZN10TABLE_LIST8get_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST17view_check_optionEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17view_check_optionEP3THDb
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_
func F__ZN10TABLE_LIST18check_single_tableEPPS_yS0_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string
func F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE19restore_blob_valuesEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE19restore_blob_valuesEP6Stringb
func F__ZN5TABLE19restore_blob_valuesEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST19process_index_hintsEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST19process_index_hintsEP5TABLE
func F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE20update_virtual_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE20update_virtual_fieldEP5Fieldb
func F__ZN5TABLE20update_virtual_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE32evaluate_update_default_functionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE32evaluate_update_default_functionEv
func F__ZN5TABLE32evaluate_update_default_functionEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE15vers_update_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE15vers_update_endEv
func F__ZN5TABLE15vers_update_endEv(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST13set_lock_typeEP3THD13thr_lock_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST13set_lock_typeEP3THD13thr_lock_type
func F__ZN10TABLE_LIST13set_lock_typeEP3THD13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST13is_with_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_with_tableEv
func F__ZN10TABLE_LIST13is_with_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE
func F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8TR_table5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8TR_table5checkEb
func F__ZN8TR_table5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Vers_history_point8fix_itemEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Vers_history_point8fix_itemEv
func F__ZN18Vers_history_point8fix_itemEv(m *base.Module, l0 int32)

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27adjust_time_range_with_warnP3THDP13st_mysql_timej github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z27adjust_time_range_with_warnP3THDP13st_mysql_timej
func F__Z27adjust_time_range_with_warnP3THDP13st_mysql_timej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb
func F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm
func F__Z14calc_time_diffPK13st_mysql_timeS1_iPyPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z10my_tz_findP3THDPK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z10my_tz_findP3THDPK6String
func F__Z10my_tz_findP3THDPK6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj
func F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6Unique5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6Unique5flushEv
func F__ZN6Unique5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14partition_info9get_cloneEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info9get_cloneEP3THDb
func F__ZN14partition_info9get_cloneEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info14vers_init_infoEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14partition_info14vers_init_infoEP3THD
func F__ZN14partition_info14vers_init_infoEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info13set_part_exprEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14partition_info13set_part_exprEP3THDP4Itemb
func F__ZN14partition_info13set_part_exprEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info16add_column_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info16add_column_valueEP3THD
func F__ZN14partition_info16add_column_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16init_column_partEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info16init_column_partEP3THD
func F__ZN14partition_info16init_column_partEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD
func F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info21add_column_list_valueEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14partition_info21add_column_list_valueEP3THDP4Item
func F__ZN14partition_info21add_column_list_valueEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj
func F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK14partition_info24error_if_requires_valuesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK14partition_info24error_if_requires_valuesEv
func F__ZNK14partition_info24error_if_requires_valuesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14partition_info17vers_set_intervalEP3THDP4Item13interval_typeS3_bPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info17vers_set_intervalEP3THDP4Item13interval_typeS3_bPKc
func F__ZN14partition_info17vers_set_intervalEP3THDP4Item13interval_typeS3_bPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN14partition_info14vers_set_limitEybPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14partition_info14vers_set_limitEybPKc
func F__ZN14partition_info14vers_set_limitEybPKc(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info17set_key_algorithmEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info17set_key_algorithmEPK25st_mysql_const_lex_string
func F__ZN14partition_info17set_key_algorithmEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22init_global_user_statsv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22init_global_user_statsv
func F__Z22init_global_user_statsv(m *base.Module)

//go:linkname F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string
func F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string
func F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Set_signal_information5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Set_signal_information5clearEv
func F__ZN22Set_signal_information5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZL13check_charsetP7sys_varP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13check_charsetP7sys_varP3THDP7set_var
func F__ZL13check_charsetP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24check_collation_not_nullP7sys_varP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL24check_collation_not_nullP7sys_varP3THDP7set_var
func F__ZL24check_collation_not_nullP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb
func F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MHNSW_Share8get_nodeEPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share8get_nodeEPKv
func F__ZN11MHNSW_Share8get_nodeEPKv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11FVectorNode16load_from_recordEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11FVectorNode16load_from_recordEP5TABLE
func F__ZN11FVectorNode16load_from_recordEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb
func F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev
func F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev(m *base.Module, l0 int32)

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__215basic_streambufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4openEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z12ut_print_bufP8_IO_FILEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12ut_print_bufP8_IO_FILEPKvm
func F__Z12ut_print_bufP8_IO_FILEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9ut_strerr7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9ut_strerr7dberr_t
func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsE7dberr_t
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib4warnD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib4warnD2Ev
func F__ZN2ib4warnD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib5errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib5errorD2Ev
func F__ZN2ib5errorD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_
func F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv
func F__Z18rbt_create_arg_cmpmPFiPKvS0_S0_EPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t
func F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E
func F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE
func F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN14ssux_lock_implILb1EE7wr_waitEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14ssux_lock_implILb1EE7wr_waitEj
func F__ZN14ssux_lock_implILb1EE7wr_waitEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv
func F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9srw_lock_ILb1EE7wr_waitEv
func F__ZN9srw_lock_ILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile5closeEv
func F__ZN8Datafile5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile14open_read_onlyEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Datafile14open_read_onlyEb
func F__ZN8Datafile14open_read_onlyEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention
func F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8Datafile14validate_to_ddEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Datafile14validate_to_ddEjj
func F__ZN8Datafile14validate_to_ddEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb(m *base.Module) int32

//go:linkname F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE
func F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb
func F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL26lock_prdt_update_split_lowP11buf_block_tP9lock_prdtS2_9page_id_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL26lock_prdt_update_split_lowP11buf_block_tP9lock_prdtS2_9page_id_tj
func F__ZL26lock_prdt_update_split_lowP11buf_block_tP9lock_prdtS2_9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t
func F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z22eval_node_free_val_bufPv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22eval_node_free_val_bufPv
func F__Z22eval_node_free_val_bufPv(m *base.Module, l0 int32)

//go:linkname F__Z14sym_tab_add_idP9sym_tab_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14sym_tab_add_idP9sym_tab_tPhm
func F__Z14sym_tab_add_idP9sym_tab_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv
func F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm
func F__ZL31opt_look_for_col_in_cond_beforemmP11func_node_tP10sel_node_tmPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t
func F__ZL18opt_find_copy_colsP10sel_node_tmP11func_node_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm
func F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm
func F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t
func F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z21buf_read_ahead_linear9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21buf_read_ahead_linear9page_id_t
func F__Z21buf_read_ahead_linear9page_id_t(m *base.Module, l0 int64)

//go:linkname F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm
func F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t
func F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ZN5mtr_t7encryptEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7encryptEv
func F__ZN5mtr_t7encryptEv(m *base.Module, l0 int32) int32

//go:linkname F_posix_fadvise github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_posix_fadvise
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb
func F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16fts_get_table_idPK11fts_table_tPc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16fts_get_table_idPK11fts_table_tPc
func F__Z16fts_get_table_idPK11fts_table_tPc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t
func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj
func F__Z19dict_hdr_get_new_idP5trx_tPyS1_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19fil_page_decompressPhS_j github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19fil_page_decompressPhS_j
func F__Z19fil_page_decompressPhS_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc
func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import
func F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_
func F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19row_create_prebuiltP12dict_table_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19row_create_prebuiltP12dict_table_tm
func F__Z19row_create_prebuiltP12dict_table_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t
func F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t
func F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t
func F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_
func F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t
func F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t
func F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z29dict_create_index_tree_in_memP12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z29dict_create_index_tree_in_memP12dict_index_tP5trx_t
func F__Z29dict_create_index_tree_in_memP12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t
func F__ZL21dict_foreign_eval_sqlP11pars_info_tPKcS2_S2_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode
func F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t
func F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29row_undo_search_clust_to_pcurP11undo_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29row_undo_search_clust_to_pcurP11undo_node_t
func F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m *base.Module, l0 int32) int32

//go:linkname F__Z22trx_rollback_recoveredb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22trx_rollback_recoveredb
func F__Z22trx_rollback_recoveredb(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t
func F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t
func F__Z26fts_config_set_index_valueP5trx_tP12dict_index_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm
func F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t
func F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL16fts_select_indexPK15charset_info_stPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL16fts_select_indexPK15charset_info_stPKhm
func F__ZL16fts_select_indexPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t
func F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t
func F__ZL17fts_zip_read_wordP9fts_zip_tP12fts_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16fts_cache_createP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16fts_cache_createP12dict_table_t
func F__Z16fts_cache_createP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__Z21fts_index_get_charsetP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21fts_index_get_charsetP12dict_index_t
func F__Z21fts_index_get_charsetP12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__Z15fts_cache_clearP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fts_cache_clearP11fts_cache_t
func F__Z15fts_cache_clearP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL17fts_cache_destroyP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17fts_cache_destroyP11fts_cache_t
func F__ZL17fts_cache_destroyP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL14fts_drop_tableP5trx_tPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14fts_drop_tableP5trx_tPKcb
func F__ZL14fts_drop_tableP5trx_tPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL14fts_lock_tableP5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14fts_lock_tableP5trx_tPKc
func F__ZL14fts_lock_tableP5trx_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty
func F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z14fts_trx_createP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14fts_trx_createP5trx_t
func F__Z14fts_trx_createP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z15fts_init_doc_idPK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15fts_init_doc_idPK12dict_table_t
func F__Z15fts_init_doc_idPK12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t
func F__Z14fts_write_nodeP5trx_tPP10que_fork_tP11fts_table_tP12fts_string_tP10fts_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__Z23row_merge_build_indexesP5trx_tP12dict_table_tS2_bPP12dict_index_tPKmmP5TABLEPK8dtuple_tS7_mR13ib_sequence_tbP16ut_stage_alter_tPK16dict_add_v_col_tS9_bPKNSt3__23mapIjP10dict_col_tNSK_4lessIjEENSK_9allocatorINSK_4pairIKjSN_EEEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23row_merge_build_indexesP5trx_tP12dict_table_tS2_bPP12dict_index_tPKmmP5TABLEPK8dtuple_tS7_mR13ib_sequence_tbP16ut_stage_alter_tPK16dict_add_v_col_tS9_bPKNSt3__23mapIjP10dict_col_tNSK_4lessIjEENSK_9allocatorINSK_4pairIKjSN_EEEEEE
func F__Z23row_merge_build_indexesP5trx_tP12dict_table_tS2_bPP12dict_index_tPKmmP5TABLEPK8dtuple_tS7_mR13ib_sequence_tbP16ut_stage_alter_tPK16dict_add_v_col_tS9_bPKNSt3__23mapIjP10dict_col_tNSK_4lessIjEENSK_9allocatorINSK_4pairIKjSN_EEEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32

//go:linkname F__ZN16row_merge_bulk_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16row_merge_bulk_tD2Ev
func F__ZN16row_merge_bulk_tD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t
func F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30mach_read_next_much_compressedPPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30mach_read_next_much_compressedPPKh
func F__ZL30mach_read_next_much_compressedPPKh(m *base.Module, l0 int32) int64

//go:linkname F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t
func F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t
func F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy
func F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb
func F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t
func F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t
func F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t
func F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t
func F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm
func F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj
func F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t
func F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb
func F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t
func F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15upd_node_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15upd_node_createP16mem_block_info_t
func F__Z15upd_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z44row_upd_index_replace_new_col_vals_index_posP8dtuple_tPK12dict_index_tPK5upd_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z44row_upd_index_replace_new_col_vals_index_posP8dtuple_tPK12dict_index_tPK5upd_tP16mem_block_info_t
func F__Z44row_upd_index_replace_new_col_vals_index_posP8dtuple_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh
func F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm
func F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24pars_resolve_exp_columnsP10sym_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24pars_resolve_exp_columnsP10sym_node_tPv
func F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8pars_sqlP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z8pars_sqlP11pars_info_tPKc
func F__Z8pars_sqlP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm
func F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj
func F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy
func F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25pars_info_add_ull_literalP11pars_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25pars_info_add_ull_literalP11pars_info_tPKcy
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z35dict_stats_persistent_storage_checkb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z35dict_stats_persistent_storage_checkb
func F__Z35dict_stats_persistent_storage_checkb(m *base.Module) int32

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t16stats_mutex_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_table_t16stats_mutex_lockEv
func F__ZN12dict_table_t16stats_mutex_lockEv(m *base.Module, l0 int32)

//go:linkname F__Z27dict_stats_update_transientP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27dict_stats_update_transientP5trx_tP12dict_table_t
func F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t
func F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15my_error_innodb7dberr_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15my_error_innodb7dberr_tPKcm
func F__Z15my_error_innodb7dberr_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t
func F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt
func F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t
func F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t
func F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t
func F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm
func F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t
func F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15sel_node_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15sel_node_createP16mem_block_info_t
func F__Z15sel_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN11ib_vcol_rowD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ib_vcol_rowD2Ev
func F__ZN11ib_vcol_rowD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_
func F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24que_graph_free_recursivePv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24que_graph_free_recursivePv
func F__Z24que_graph_free_recursivePv(m *base.Module, l0 int32)

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z15que_run_threadsP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15que_run_threadsP9que_thr_t
func F__Z15que_run_threadsP9que_thr_t(m *base.Module, l0 int32)

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11purge_sys_t12is_purgeableEy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK11purge_sys_t12is_purgeableEy
func F__ZNK11purge_sys_t12is_purgeableEy(m *base.Module, l0 int64) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32)

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb
func F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t
func F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F__Z25lock_move_reorganize_pagePK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25lock_move_reorganize_pagePK11buf_block_tPKh
func F__Z25lock_move_reorganize_pagePK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh
func F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_
func F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem
func F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z23lock_update_split_rightPK11buf_block_tS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23lock_update_split_rightPK11buf_block_tS1_
func F__Z23lock_update_split_rightPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24lock_update_node_pointerPK11buf_block_tS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24lock_update_node_pointerPK11buf_block_tS1_
func F__Z24lock_update_node_pointerPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22lock_update_root_raiseRK11buf_block_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22lock_update_root_raiseRK11buf_block_t9page_id_t
func F__Z22lock_update_root_raiseRK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z22lock_update_split_leftPK11buf_block_tS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22lock_update_split_leftPK11buf_block_tS1_
func F__Z22lock_update_split_leftPK11buf_block_tS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z36lock_rec_reset_and_inherit_gap_locksRK11buf_block_t9page_id_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36lock_rec_reset_and_inherit_gap_locksRK11buf_block_t9page_id_tmm
func F__Z36lock_rec_reset_and_inherit_gap_locksRK11buf_block_t9page_id_tmm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z18lock_update_insertPK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18lock_update_insertPK11buf_block_tPKh
func F__Z18lock_update_insertPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh
func F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t
func F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15lock_rec_unlockP5trx_tRK11buf_block_tPKh9lock_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15lock_rec_unlockP5trx_tRK11buf_block_tPKh9lock_mode
func F__Z15lock_rec_unlockP5trx_tRK11buf_block_tPKh9lock_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t
func F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t
func F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t
func F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__210__stdinbufIcE9__getcharEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__210__stdinbufIcE9__getcharEb
func F__ZNSt3__210__stdinbufIcE9__getcharEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv
func F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv
func F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__Z19dict_mem_index_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19dict_mem_index_freeP12dict_index_t
func F__Z19dict_mem_index_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_
func F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32btr_search_update_hash_on_deleteP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_search_update_hash_on_deleteP9btr_cur_t
func F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m *base.Module, l0 int32)

//go:linkname F__Z32btr_search_update_hash_on_insertP9btr_cur_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32btr_search_update_hash_on_insertP9btr_cur_tb
func F__Z32btr_search_update_hash_on_insertP9btr_cur_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t
func F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15btr_read_failed7dberr_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15btr_read_failed7dberr_tRK12dict_index_t
func F__Z15btr_read_failed7dberr_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15btr_page_createP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15btr_page_createP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t
func F__Z15btr_page_createP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t
func F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t
func F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t
func F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy
func F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t
func F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t
func F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t
func F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t
func F__Z17btr_reset_instantRK12dict_index_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t
func F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t
func F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9xdes_initRK11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9xdes_initRK11buf_block_tPhP5mtr_t
func F__Z9xdes_initRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t
func F__Z13xdes_set_freeILb0EEvRK11buf_block_tPhmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t
func F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t
func F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t
func F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb
func F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm
func F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t
func F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14fsp_xdes_resetjjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL14fsp_xdes_resetjjP5mtr_t
func F__ZL14fsp_xdes_resetjjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t
func F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m *base.Module, l0 int32)

//go:linkname F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t
func F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_
func F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_
func F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry
func F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo11flush_up_toEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11flush_up_toEyj
func F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z16crc32_pread_pageiPhjm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16crc32_pread_pageiPhjm
func F__Z16crc32_pread_pageiPhjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS
func F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZN17ibb_file_oob_refs11oob_ref_incEyP7LF_PINSb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17ibb_file_oob_refs11oob_ref_incEyP7LF_PINSb
func F__ZN17ibb_file_oob_refs11oob_ref_incEyP7LF_PINSb(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS
func F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS(m *base.Module, l0 int64, l1 int32)

//go:linkname F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data
func F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19binlog_chunk_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19binlog_chunk_readerD2Ev
func F__ZN19binlog_chunk_readerD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19binlog_chunk_reader18fetch_current_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader18fetch_current_pageEv
func F__ZN19binlog_chunk_reader18fetch_current_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19binlog_chunk_reader9read_dataEPhib github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19binlog_chunk_reader9read_dataEPhib
func F__ZN19binlog_chunk_reader9read_dataEPhib(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE
func F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19binlog_chunk_reader4seekEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19binlog_chunk_reader4seekEyy
func F__ZN19binlog_chunk_reader4seekEyy(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec
func F__ZN23ha_innodb_binlog_reader14wait_availableEP3THDPK8timespec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty
func F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN11page_recv_t6recs_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11page_recv_t6recs_t5clearEv
func F__ZN11page_recv_t6recs_t5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZL22fil_node_open_file_lowP10fil_node_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22fil_node_open_file_lowP10fil_node_tPKhb
func F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11fil_space_t19acquire_and_prepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t19acquire_and_prepareEv
func F__ZN11fil_space_t19acquire_and_prepareEv(m *base.Module, l0 int32) int32

//go:linkname F__Z16fil_space_extendP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16fil_space_extendP11fil_space_tj
func F__Z16fil_space_extendP11fil_space_tj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11fil_space_t10reopen_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11fil_space_t10reopen_allEv
func F__ZN11fil_space_t10reopen_allEv(m *base.Module)

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t4dropEjP13pfs_os_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t4dropEjP13pfs_os_file_t
func F__ZN11fil_space_t4dropEjP13pfs_os_file_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_
func F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fsp_flags_try_adjustP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20fsp_flags_try_adjustP11fil_space_tj
func F__Z20fsp_flags_try_adjustP11fil_space_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL30os_file_handle_error_cond_exitPKcS0_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30os_file_handle_error_cond_exitPKcS0_bb
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z29os_file_delete_if_exists_funcPKcPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z29os_file_delete_if_exists_funcPKcPb
func F__Z29os_file_delete_if_exists_funcPKcPb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__Z18os_file_get_statusPKcP14os_file_stat_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18os_file_get_statusPKcP14os_file_stat_tbb
func F__Z18os_file_get_statusPKcP14os_file_stat_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z6os_aioRK9IORequestPvym github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z6os_aioRK9IORequestPvym
func F__Z6os_aioRK9IORequestPvym(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN11fil_space_t11flush_freedEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t11flush_freedEb
func F__ZN11fil_space_t11flush_freedEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20buf_flush_list_spaceP11fil_space_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_list_spaceP11fil_space_tPm
func F__Z20buf_flush_list_spaceP11fil_space_tPm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19log_make_checkpointv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19log_make_checkpointv
func F__Z19log_make_checkpointv(m *base.Module)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t6crc32cEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t6crc32cEv
func F__ZN5mtr_t6crc32cEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12commit_filesEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t12commit_filesEy
func F__ZN5mtr_t12commit_filesEy(m *base.Module, l0 int32, l1 int64) int64

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t4initEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t4initEP11buf_block_t
func F__ZN5mtr_t4initEP11buf_block_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z11page_createP11buf_block_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11page_createP11buf_block_tP5mtr_tb
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t6memsetEPK11buf_block_tmmh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t6memsetEPK11buf_block_tmmh
func F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t
func F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t
func F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t
func F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24page_delete_rec_list_endPhP11buf_block_tP12dict_index_tmmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24page_delete_rec_list_endPhP11buf_block_tP12dict_index_tmmP5mtr_t
func F__Z24page_delete_rec_list_endPhP11buf_block_tP12dict_index_tmmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26page_delete_rec_list_startPhP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26page_delete_rec_list_startPhP11buf_block_tP12dict_index_tP5mtr_t
func F__Z26page_delete_rec_list_startPhP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t
func F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t
func F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21dict_load_table_on_idy17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21dict_load_table_on_idy17dict_err_ignore_t
func F__Z21dict_load_table_on_idy17dict_err_ignore_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_
func F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t
func F__Z23dict_acquire_mdl_sharedILb0EEP12dict_table_tS1_P11MDL_contextPP10MDL_ticket15dict_table_op_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_stats4openEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10dict_stats4openEP3THD
func F__ZN10dict_stats4openEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10dict_stats5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10dict_stats5closeEv
func F__ZN10dict_stats5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_
func F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb
func F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t
func F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t
func F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_
func F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm
func F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12dict_fs2utf8PKcPcmS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dict_fs2utf8PKcPcmS1_m
func F__Z12dict_fs2utf8PKcPcmS1_m(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12mem_heap_dupP16mem_block_info_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12mem_heap_dupP16mem_block_info_tPKvm
func F__Z12mem_heap_dupP16mem_block_info_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_
func F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt
func F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm
func F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12rec_validatePKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12rec_validatePKhPKt
func F__Z12rec_validatePKhPKt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print
func F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t
func F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19page_zip_decompressP14page_zip_des_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19page_zip_decompressP14page_zip_des_tPhm
func F__Z19page_zip_decompressP14page_zip_des_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23page_zip_write_node_ptrP11buf_block_tPhmmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23page_zip_write_node_ptrP11buf_block_tPhmmP5mtr_t
func F__Z23page_zip_write_node_ptrP11buf_block_tPhmmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t
func F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t
func F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18page_zip_copy_recsP11buf_block_tPK14page_zip_des_tPKhP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18page_zip_copy_recsP11buf_block_tPK14page_zip_des_tPKhP12dict_index_tP5mtr_t
func F__Z18page_zip_copy_recsP11buf_block_tPK14page_zip_des_tPKhP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z13buf_is_zeroesN3st_4spanIKhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13buf_is_zeroesN3st_4spanIKhEE
func F__Z13buf_is_zeroesN3st_4spanIKhEE(m *base.Module, l0 int32) int32

//go:linkname F__ZN10buf_pool_t14scratch_buffer7reserveEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10buf_pool_t14scratch_buffer7reserveEv
func F__ZN10buf_pool_t14scratch_buffer7reserveEv(m *base.Module) int32

//go:linkname F__ZN9range_set9add_rangeE7range_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9range_set9add_rangeE7range_t
func F__ZN9range_set9add_rangeE7range_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t
func F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t
func F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30buf_page_verify_crypt_checksumPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z30buf_page_verify_crypt_checksumPKhj
func F__Z30buf_page_verify_crypt_checksumPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__Z21buf_LRU_truncate_tempj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21buf_LRU_truncate_tempj
func F__Z21buf_LRU_truncate_tempj(m *base.Module, l0 int32)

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

//go:linkname F__ZN11purge_sys_t18wake_if_not_activeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11purge_sys_t18wake_if_not_activeEv
func F__ZN11purge_sys_t18wake_if_not_activeEv(m *base.Module)

//go:linkname F__ZN17group_commit_lock7acquireEyPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17group_commit_lock7acquireEyPK19completion_callback
func F__ZN17group_commit_lock7acquireEyPK19completion_callback(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN17group_commit_lock7releaseEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17group_commit_lock7releaseEy
func F__ZN17group_commit_lock7releaseEy(m *base.Module, l0 int32, l1 int64) int64

//go:linkname F__ZL9log_flushy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL9log_flushy
func F__ZL9log_flushy(m *base.Module, l0 int64) int64

//go:linkname F__Z17get_log_file_pathPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17get_log_file_pathPKc
func F__Z17get_log_file_pathPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__Z15innodb_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15innodb_shutdownv
func F__Z15innodb_shutdownv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5trx_t11evict_tableEyb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5trx_t11evict_tableEyb
func F__ZN5trx_t11evict_tableEyb(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZL13trx_start_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13trx_start_lowP5trx_tb
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_
func F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14yy_fatal_errorPKcPv_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL14yy_fatal_errorPKcPv_1
func F__ZL14yy_fatal_errorPKcPv_1(m *base.Module, l0 int32)

//go:linkname F__ZN6detail10scope_exitIZL28i_s_dict_fill_sys_tablestatsP3THDP12dict_table_tP5TABLEE3_x24_0ED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6detail10scope_exitIZL28i_s_dict_fill_sys_tablestatsP3THDP12dict_table_tP5TABLEE3_x24_0ED2Ev
func F__ZN6detail10scope_exitIZL28i_s_dict_fill_sys_tablestatsP3THDP12dict_table_tP5TABLEE3_x24_0ED2Ev(m *base.Module, l0 int32)

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20normalize_table_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20normalize_table_namePcmPKc
func F__Z20normalize_table_namePcmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t
func F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t
func F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11ib_senderrfP3THD14ib_log_level_tjz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11ib_senderrfP3THD14ib_log_level_tjz
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb
func F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11ha_innobase8info_lowEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase8info_lowEjb
func F__ZN11ha_innobase8info_lowEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17innobase_strnxfrmPK15charset_info_stPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17innobase_strnxfrmPK15charset_info_stPKhm
func F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase19change_active_indexEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase19change_active_indexEj
func F__ZN11ha_innobase19change_active_indexEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t
func F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_
func F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11ha_innobase17get_error_messageEiP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11ha_innobase17get_error_messageEiP6String
func F__ZN11ha_innobase17get_error_messageEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL41innobase_query_caching_of_table_permittedP3THDPKcjPy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL41innobase_query_caching_of_table_permittedP3THDPKcjPy
func F__ZL41innobase_query_caching_of_table_permittedP3THDPKcjPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE
func F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m *base.Module, l0 int32)

//go:linkname F__Z37innobase_report_computed_value_failedP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z37innobase_report_computed_value_failedP8dtuple_t
func F__Z37innobase_report_computed_value_failedP8dtuple_t(m *base.Module, l0 int32)

//go:linkname F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb
func F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F_hp_free_level github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_free_level
func F_hp_free_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_hp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_clear
func F_hp_clear(m *base.Module, l0 int32)

//go:linkname F_heap_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_heap_create
func F_heap_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_hp_close github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_close
func F_hp_close(m *base.Module, l0 int32) int32

//go:linkname F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info
func F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_myrg_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_myrg_extra
func F_myrg_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__myrg_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__myrg_init_queue
func F__myrg_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__myrg_mi_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__myrg_mi_read_record
func F__myrg_mi_read_record(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_
func F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Assoc_array_dataD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Assoc_array_dataD2Ev
func F__ZN16Assoc_array_dataD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN32Item_splocal_assoc_array_element14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN32Item_splocal_assoc_array_element14append_for_logEP3THDP6String
func F__ZN32Item_splocal_assoc_array_element14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK23Item_field_packable_row6unpackEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK23Item_field_packable_row6unpackEv
func F__ZNK23Item_field_packable_row6unpackEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_
func F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK5Inet49to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Inet49to_stringEPcm
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL5inet4v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL5inet4v
func F__ZL5inet4v(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN6UUIDv79constructEPc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6UUIDv79constructEPc
func F__ZN6UUIDv79constructEPc(m *base.Module, l0 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket
func F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket
func F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration
func F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE17write_record_dataEPhPb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10JOIN_CACHE17write_record_dataEPhPb
func F__ZN10JOIN_CACHE17write_record_dataEPhPb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv
func F__ZN25Mrr_ordered_rndpos_reader24refill_from_index_readerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer
func F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl10dsmrr_nextEPPv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10DsMrr_impl10dsmrr_nextEPPv
func F__ZN10DsMrr_impl10dsmrr_nextEPPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22uses_index_fields_onlyP4ItemP5TABLEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22uses_index_fields_onlyP4ItemP5TABLEjb
func F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect
func F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z33check_and_do_in_subquery_rewritesP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z33check_and_do_in_subquery_rewritesP4JOIN
func F__Z33check_and_do_in_subquery_rewritesP4JOIN(m *base.Module, l0 int32) int32

//go:linkname F__ZL26replace_where_subconditionP4JOINPP4ItemS2_S2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL26replace_where_subconditionP4JOINPP4ItemS2_S2_b
func F__ZL26replace_where_subconditionP4JOINPP4ItemS2_S2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE
func F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24pull_out_semijoin_tablesP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24pull_out_semijoin_tablesP4JOIN
func F__Z24pull_out_semijoin_tablesP4JOIN(m *base.Module, l0 int32) int32

//go:linkname F__ZL24get_tmp_table_rec_length20Bounds_checked_arrayIP4ItemEjPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL24get_tmp_table_rec_length20Bounds_checked_arrayIP4ItemEjPb
func F__ZL24get_tmp_table_rec_length20Bounds_checked_arrayIP4ItemEjPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN15Join_plan_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4JOIN15Join_plan_stateD2Ev
func F__ZN4JOIN15Join_plan_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19engine_option_value4linkEPPS_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19engine_option_value4linkEPPS_S1_
func F__ZN19engine_option_value4linkEPPS_S1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root
func F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option
func F__Z28resolve_sysvar_table_optionsP25st_ha_create_table_option(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN11Json_writer10add_memberEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer10add_memberEPKc
func F__ZN11Json_writer10add_memberEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Json_writer6add_llEx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Json_writer6add_llEx
func F__ZN11Json_writer6add_llEx(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer7add_ullEy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer7add_ullEy
func F__ZN11Json_writer7add_ullEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer7add_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer7add_strEPKcm
func F__ZN11Json_writer7add_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Json_writer10add_doubleEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10add_doubleEd
func F__ZN11Json_writer10add_doubleEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN11Json_writer8add_boolEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer8add_boolEb
func F__ZN11Json_writer8add_boolEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer8add_nullEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer8add_nullEv
func F__ZN11Json_writer8add_nullEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer7add_strEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer7add_strEPKc
func F__ZN11Json_writer7add_strEPKc(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state
func F__ZN21rpl_binlog_state_base13is_before_posEP22slave_connection_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Gtid_index_writer22alloc_level_if_missingEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Gtid_index_writer22alloc_level_if_missingEj
func F__ZN17Gtid_index_writer22alloc_level_if_missingEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj
func F__ZN17Gtid_index_writer12write_recordEjPK8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN20Explain_table_accessD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20Explain_table_accessD2Ev
func F__ZN20Explain_table_accessD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj
func F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24my_timestamp_from_binaryP10my_timevalPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24my_timestamp_from_binaryP10my_timevalPKhj
func F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb
func F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK38Lex_exact_charset_opt_extended_collate18find_bin_collationEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK38Lex_exact_charset_opt_extended_collate18find_bin_collationEv
func F__ZNK38Lex_exact_charset_opt_extended_collate18find_bin_collationEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK38Lex_exact_charset_opt_extended_collate29find_mapped_default_collationEP8Sql_usedRK24Charset_collation_map_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK38Lex_exact_charset_opt_extended_collate29find_mapped_default_collationEP8Sql_usedRK24Charset_collation_map_st
func F__ZNK38Lex_exact_charset_opt_extended_collate29find_mapped_default_collationEP8Sql_usedRK24Charset_collation_map_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN25Lex_extended_collation_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN25Lex_extended_collation_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset
func F__ZN25Lex_extended_collation_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN25Lex_extended_collation_st11set_by_nameEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN25Lex_extended_collation_st11set_by_nameEPKcm
func F__ZN25Lex_extended_collation_st11set_by_nameEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation
func F__ZN38Lex_exact_charset_opt_extended_collate30merge_exact_collation_overrideERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st
func F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset
func F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context
func F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string
func F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string
func F__ZN12Type_handler24handler_by_name_or_errorEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st
func F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t
func F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj
func F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim
func F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8DatetimeC2EP3THDRK10my_timeval github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8DatetimeC2EP3THDRK10my_timeval
func F__ZN8DatetimeC2EP3THDRK10my_timeval(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Datetime19round_or_invalidateEP3THDjPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Datetime19round_or_invalidateEP3THDjPi
func F__ZN8Datetime19round_or_invalidateEP3THDjPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt
func F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys
func F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t
func F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4DateC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4DateC2EP3THDP4Item
func F__ZN4DateC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8DatetimeC2EP3THDP4Item
func F__ZN8DatetimeC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_
func F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb
func F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21wrong_precision_errorjP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21wrong_precision_errorjP4Itemj
func F__ZL21wrong_precision_errorjP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes
func F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b
func F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb
func F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK24Type_handler_time_common19create_literal_itemEP3THDPKcmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK24Type_handler_time_common19create_literal_itemEP3THDPKcmPK15charset_info_stb
func F__ZNK24Type_handler_time_common19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_composite19illegal_method_callEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Item_composite19illegal_method_callEPKc
func F__ZN14Item_composite19illegal_method_callEPKc(m *base.Module)

//go:linkname F__ZNK10StringPack6unpackEPhPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10StringPack6unpackEPhPKhS2_j
func F__ZNK10StringPack6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN24Type_handler_json_common15type_collectionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN24Type_handler_json_common15type_collectionEv
func F__ZN24Type_handler_json_common15type_collectionEv(m *base.Module) int32

//go:linkname F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes
func F__ZN11GeomTypeStrC2ERK12Type_handlerRK20Type_geom_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__ZL15tc_remove_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15tc_remove_tableP5TABLE
func F__ZL15tc_remove_tableP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_encryption_scheme_decrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_encryption_scheme_decrypt
func F_encryption_scheme_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32

//go:linkname F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_
func F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Partition_read_cursorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Partition_read_cursorD2Ev
func F__ZN21Partition_read_cursorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Rowid_seq_cursorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Rowid_seq_cursorD2Ev
func F__ZN16Rowid_seq_cursorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Window_func_runner4execEP3THDP5TABLEP9SORT_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Window_func_runner4execEP3THDP5TABLEP9SORT_INFO
func F__ZN18Window_func_runner4execEP3THDP5TABLEP9SORT_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Partition_read_cursor4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN21Partition_read_cursor4nextEv
func F__ZN21Partition_read_cursor4nextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Table_read_cursor5fetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Table_read_cursor5fetchEv
func F__ZN17Table_read_cursor5fetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11With_clause16add_with_elementEP12With_element github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11With_clause16add_with_elementEP12With_element
func F__ZN11With_clause16add_with_elementEP12With_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause
func F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l
func F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12With_element28check_unrestricted_recursiveEP13st_select_lexRyS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12With_element28check_unrestricted_recursiveEP13st_select_lexRyS2_
func F__ZN12With_element28check_unrestricted_recursiveEP13st_select_lexRyS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17list_strlex_printP3THDP6StringP4ListI13Lex_ident_sysEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17list_strlex_printP3THDP6StringP4ListI13Lex_ident_sysEb
func F__Z17list_strlex_printP3THDP6StringP4ListI13Lex_ident_sysEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19sequence_definition18value_type_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19sequence_definition18value_type_handlerEv
func F__ZN19sequence_definition18value_type_handlerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19sequence_definition16check_and_adjustEP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19sequence_definition16check_and_adjustEP3THDbb
func F__ZN19sequence_definition16check_and_adjustEP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19sequence_definition11read_fieldsEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sequence_definition11read_fieldsEP5TABLE
func F__ZN19sequence_definition11read_fieldsEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb
func F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table
func F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb
func F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE
func F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD30log_events_and_free_tmp_sharesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD30log_events_and_free_tmp_sharesEv
func F__ZN3THD30log_events_and_free_tmp_sharesEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE
func F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13backup_unlockP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13backup_unlockP3THD
func F__Z13backup_unlockP3THD(m *base.Module, l0 int32)

//go:linkname F__Z14backup_log_ddlPK15backup_log_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14backup_log_ddlPK15backup_log_info
func F__Z14backup_log_ddlPK15backup_log_info(m *base.Module, l0 int32)

//go:linkname F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD
func F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN25add_keyuses_for_splittingEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4JOIN25add_keyuses_for_splittingEv
func F__ZN4JOIN25add_keyuses_for_splittingEv(m *base.Module, l0 int32)

//go:linkname F__ZNK5TABLE25trace_range_rowid_filtersEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK5TABLE25trace_range_rowid_filtersEP3THD
func F__ZNK5TABLE25trace_range_rowid_filtersEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Opt_trace_context13delete_tracesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Opt_trace_context13delete_tracesEv
func F__ZN17Opt_trace_context13delete_tracesEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer14add_table_nameEPK13st_join_table
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9XID_STATE14er_xaer_rmfailEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9XID_STATE14er_xaer_rmfailEv
func F__ZNK9XID_STATE14er_xaer_rmfailEv(m *base.Module, l0 int32)

//go:linkname F__Z23xa_trans_force_rollbackP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23xa_trans_force_rollbackP3THD
func F__Z23xa_trans_force_rollbackP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Json_table_nested_path16init_json_engineEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Json_table_nested_path16init_json_engineEv
func F__ZN22Json_table_nested_path16init_json_engineEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string
func F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z31push_table_function_arg_contextP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z31push_table_function_arg_contextP3LEXP11st_mem_root
func F__Z31push_table_function_arg_contextP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL34get_disallowed_table_deps_for_listP11st_mem_rootP10TABLE_LISTP4ListIS1_ES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL34get_disallowed_table_deps_for_listP11st_mem_rootP10TABLE_LISTP4ListIS1_ES5_
func F__ZL34get_disallowed_table_deps_for_listP11st_mem_rootP10TABLE_LISTP4ListIS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb
func F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL14add_extra_depsP4ListI10TABLE_LISTEy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14add_extra_depsP4ListI10TABLE_LISTEy
func F__ZL14add_extra_depsP4ListI10TABLE_LISTEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi
func F__ZN17Histogram_json_hb11find_bucketEPK5FieldPKhPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13sp_lex_keeper23reset_lex_and_exec_coreEP3THDPjbP8sp_instrb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13sp_lex_keeper23reset_lex_and_exec_coreEP3THDPjbP8sp_instrb
func F__ZN13sp_lex_keeper23reset_lex_and_exec_coreEP3THDPjbP8sp_instrb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Opt_hints13check_unfixedEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Opt_hints13check_unfixedEP3THD
func F__ZN9Opt_hints13check_unfixedEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb
func F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_
func F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path3setEOS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path3setEOS_
func F__ZN8Sql_path3setEOS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Event_parse_data12new_instanceEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Event_parse_data12new_instanceEP3THD
func F__ZN16Event_parse_data12new_instanceEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZL10MYSQLerrorP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL10MYSQLerrorP3THDPKc
func F__ZL10MYSQLerrorP3THDPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4ListI4ItemE4makeEP11st_mem_rootPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4ListI4ItemE4makeEP11st_mem_rootPS0_
func F__ZN4ListI4ItemE4makeEP11st_mem_rootPS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRb
func F__ZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Alter_info5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Alter_info5resetEv
func F__ZN10Alter_info5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX27stmt_create_procedure_startERK14DDL_options_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27stmt_create_procedure_startERK14DDL_options_st
func F__ZN3LEX27stmt_create_procedure_startERK14DDL_options_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10sp_package23add_routine_declarationEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10sp_package23add_routine_declarationEP3LEX
func F__ZN10sp_package23add_routine_declarationEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10sp_package26add_routine_implementationEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10sp_package26add_routine_implementationEP3LEX
func F__ZN10sp_package26add_routine_implementationEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_pcontext17declare_conditionEP3THDRK16Lex_ident_columnP18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11sp_pcontext17declare_conditionEP3THDRK16Lex_ident_columnP18sp_condition_value
func F__ZN11sp_pcontext17declare_conditionEP3THDRK16Lex_ident_columnP18sp_condition_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_pcontext19block_label_declareEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11sp_pcontext19block_label_declareEP25st_mysql_const_lex_string
func F__ZN11sp_pcontext19block_label_declareEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX28sp_create_set_password_instrEP3THDP9USER_AUTHb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX28sp_create_set_password_instrEP3THDP9USER_AUTHb
func F__ZN3LEX28sp_create_set_password_instrEP3THDP9USER_AUTHb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD27make_text_string_filesystemEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD27make_text_string_filesystemEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st
func F__ZN3THD27make_text_string_filesystemEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD27make_text_string_connectionEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD27make_text_string_connectionEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st
func F__ZN3THD27make_text_string_connectionEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20make_text_string_sysEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD20make_text_string_sysEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st
func F__ZN3THD20make_text_string_sysEP25st_mysql_const_lex_stringPK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_st
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_st
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_hex_stringC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Item_hex_stringC2EP3THDPKcm
func F__ZN15Item_hex_stringC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_hex_hybridC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Item_hex_hybridC2EP3THDPKcm
func F__ZN15Item_hex_hybridC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st
func F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string
func F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17add_value_to_listP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17add_value_to_listP3THDP4Item
func F__Z17add_value_to_listP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN25Table_function_json_tableC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN25Table_function_json_tableC2EP4Item
func F__ZN25Table_function_json_tableC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Create_fieldC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Create_fieldC2Ev
func F__ZN12Create_fieldC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Item_func_get_user_varC2EP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_get_user_varC2EP3THDPK25st_mysql_const_lex_string
func F__ZN22Item_func_get_user_varC2EP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_set_user_varC2EP3THDPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN22Item_func_set_user_varC2EP3THDPK25st_mysql_const_lex_stringP4Item
func F__ZN22Item_func_set_user_varC2EP3THDPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Item_sum_percentile_discC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN24Item_sum_percentile_discC2EP3THDP4Item
func F__ZN24Item_sum_percentile_discC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_sum_percentile_contC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Item_sum_percentile_contC2EP3THDP4Item
func F__ZN24Item_sum_percentile_contC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_lagC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12Item_sum_lagC2EP3THDP4ItemS3_
func F__ZN12Item_sum_lagC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_sum_leadC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Item_sum_leadC2EP3THDP4ItemS3_
func F__ZN13Item_sum_leadC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_
func F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Item_sum_last_valueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Item_sum_last_valueC2EP3THDP4Item
func F__ZN19Item_sum_last_valueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Item_sum_first_valueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Item_sum_first_valueC2EP3THDP4Item
func F__ZN20Item_sum_first_valueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Item_sum_cume_distC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Item_sum_cume_distC2EP3THD
func F__ZN18Item_sum_cume_distC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21Item_sum_percent_rankC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Item_sum_percent_rankC2EP3THD
func F__ZN21Item_sum_percent_rankC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Item_sum_dense_rankC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Item_sum_dense_rankC2EP3THD
func F__ZN19Item_sum_dense_rankC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Item_sum_rankC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Item_sum_rankC2EP3THD
func F__ZN13Item_sum_rankC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Item_sum_row_numberC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Item_sum_row_numberC2EP3THD
func F__ZN19Item_sum_row_numberC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN24Item_func_json_objectaggC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Item_func_json_objectaggC2EP3THDP4ItemS3_
func F__ZN24Item_func_json_objectaggC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_sum_sumC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12Item_sum_sumC2EP3THDP4Itemb
func F__ZN12Item_sum_sumC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_sum_stdC2EP3THDP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_sum_stdC2EP3THDP4Itemj
func F__ZN12Item_sum_stdC2EP3THDP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_sum_countC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_sum_countC2EP3THDP4Item
func F__ZN14Item_sum_countC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_xorC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Item_sum_xorC2EP3THDP4Item
func F__ZN12Item_sum_xorC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Item_sum_orC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Item_sum_orC2EP3THDP4Item
func F__ZN11Item_sum_orC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_andC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Item_sum_andC2EP3THDP4Item
func F__ZN12Item_sum_andC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_func_roundC2EP3THDP4ItemS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15Item_func_roundC2EP3THDP4ItemS3_b
func F__ZN15Item_func_roundC2EP3THDP4ItemS3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_func_modC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Item_func_modC2EP3THDP4ItemS3_
func F__ZN13Item_func_modC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN22Item_date_add_intervalC2EP3THDP4ItemS3_13interval_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Item_date_add_intervalC2EP3THDP4ItemS3_13interval_typeb
func F__ZN22Item_date_add_intervalC2EP3THDP4ItemS3_13interval_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN27Item_func_current_timestampC2EP3THDt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_current_timestampC2EP3THDt
func F__ZN27Item_func_current_timestampC2EP3THDt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_func_userC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_func_userC2EP3THD
func F__ZN14Item_func_userC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_
func F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string
func F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN23Item_func_case_searchedC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_case_searchedC2EP3THDR4ListI4ItemE
func F__ZN23Item_func_case_searchedC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_func_matchC2EP3THDR4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15Item_func_matchC2EP3THDR4ListI4ItemEj
func F__ZN15Item_func_matchC2EP3THDR4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_func_divC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Item_func_divC2EP3THDP4ItemS3_
func F__ZN13Item_func_divC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_func_mulC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Item_func_mulC2EP3THDP4ItemS3_
func F__ZN13Item_func_mulC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_func_minusC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Item_func_minusC2EP3THDP4ItemS3_
func F__ZN15Item_func_minusC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_func_plusC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_func_plusC2EP3THDP4ItemS3_
func F__ZN14Item_func_plusC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Item_func_shift_rightC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Item_func_shift_rightC2EP3THDP4ItemS3_
func F__ZN21Item_func_shift_rightC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN20Item_func_shift_leftC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Item_func_shift_leftC2EP3THDP4ItemS3_
func F__ZN20Item_func_shift_leftC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Item_func_bit_andC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_bit_andC2EP3THDP4ItemS3_
func F__ZN17Item_func_bit_andC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_func_bit_orC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_func_bit_orC2EP3THDP4ItemS3_
func F__ZN16Item_func_bit_orC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_func_regexC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Item_func_regexC2EP3THDP4ItemS3_
func F__ZN15Item_func_regexC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b
func F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL6escapeP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL6escapeP3THD
func F__ZL6escapeP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_func_soundexC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_soundexC2EP3THDP4Item
func F__ZN17Item_func_soundexC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_betweenC2EP3THDP4ItemS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Item_func_betweenC2EP3THDP4ItemS3_S3_
func F__ZN17Item_func_betweenC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12Item_func_inC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_func_inC2EP3THDR4ListI4ItemE
func F__ZN12Item_func_inC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb
func F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN20Item_func_isnotfalseC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Item_func_isnotfalseC2EP3THDP4Item
func F__ZN20Item_func_isnotfalseC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Item_func_isnottrueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Item_func_isnottrueC2EP3THDP4Item
func F__ZN19Item_func_isnottrueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_istrueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Item_func_istrueC2EP3THDP4Item
func F__ZN16Item_func_istrueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_cond11add_at_headEP4ItemP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_cond11add_at_headEP4ItemP11st_mem_root
func F__ZN9Item_cond11add_at_headEP4ItemP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Item_func_xorC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Item_func_xorC2EP3THDP4ItemS3_
func F__ZN13Item_func_xorC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX11push_selectEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX11push_selectEP13st_select_lex
func F__ZN3LEX11push_selectEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_stRK25Lex_extended_collation_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_stRK25Lex_extended_collation_st
func F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX14add_constraintERK25st_mysql_const_lex_stringP19Virtual_column_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX14add_constraintERK25st_mysql_const_lex_stringP19Virtual_column_infob
func F__ZN3LEX14add_constraintERK25st_mysql_const_lex_stringP19Virtual_column_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14partition_infoC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_infoC2Ev
func F__ZN14partition_infoC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st46merge_column_collate_clause_and_collate_clauseEP8Sql_usedRK24Charset_collation_map_stRKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN45Lex_exact_charset_extended_collation_attrs_st46merge_column_collate_clause_and_collate_clauseEP8Sql_usedRK24Charset_collation_map_stRKS_
func F__ZN45Lex_exact_charset_extended_collation_attrs_st46merge_column_collate_clause_and_collate_clauseEP8Sql_usedRK24Charset_collation_map_stRKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Column_definition27set_charset_collation_attrsEP8Sql_usedRK24Charset_collation_map_stRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Column_definition27set_charset_collation_attrsEP8Sql_usedRK24Charset_collation_map_stRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN17Column_definition27set_charset_collation_attrsEP8Sql_usedRK24Charset_collation_map_stRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3LEX10add_periodE16Lex_ident_column16Lex_ident_sys_stS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX10add_periodE16Lex_ident_column16Lex_ident_sys_stS1_
func F__ZN3LEX10add_periodE16Lex_ident_column16Lex_ident_sys_stS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX7add_keyEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX7add_keyEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st
func F__ZN3LEX7add_keyEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN22Table_specification_st32add_table_option_default_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Table_specification_st32add_table_option_default_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZN22Table_specification_st32add_table_option_default_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19engine_option_valueC2ERKNS_4NameEyP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19engine_option_valueC2ERKNS_4NameEyP11st_mem_root
func F__ZN19engine_option_valueC2ERKNS_4NameEyP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN17partition_elementC2EPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17partition_elementC2EPS_
func F__ZN17partition_elementC2EPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17partition_elementC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17partition_elementC2Ev
func F__ZN17partition_elementC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX20sp_for_loop_finalizeEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20sp_for_loop_finalizeEP3THDRK15Lex_for_loop_st
func F__ZN3LEX20sp_for_loop_finalizeEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX26sp_for_loop_condition_testEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX26sp_for_loop_condition_testEP3THDRK15Lex_for_loop_st
func F__ZN3LEX26sp_for_loop_condition_testEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24sp_for_loop_declarationsEP3THDP15Lex_for_loop_stPK25st_mysql_const_lex_stringRK22Lex_for_loop_bounds_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX24sp_for_loop_declarationsEP3THDP15Lex_for_loop_stPK25st_mysql_const_lex_stringRK22Lex_for_loop_bounds_st
func F__ZN3LEX24sp_for_loop_declarationsEP3THDP15Lex_for_loop_stPK25st_mysql_const_lex_stringRK22Lex_for_loop_bounds_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7sp_head11restore_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head11restore_lexEP3THD
func F__ZN7sp_head11restore_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17sp_assignment_lexC2EP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17sp_assignment_lexC2EP3THDP3LEX
func F__ZN17sp_assignment_lexC2EP3THDP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_expr_lexC2EP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_expr_lexC2EP3THDP3LEX
func F__ZN11sp_expr_lexC2EP3THDP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value
func F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13sp_lex_cursor23sp_cursor_stmt_finalizeEP3THDRK16Lex_ident_sys_stPKcS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13sp_lex_cursor23sp_cursor_stmt_finalizeEP3THDRK16Lex_ident_sys_stPKcS6_
func F__ZN13sp_lex_cursor23sp_cursor_stmt_finalizeEP3THDRK16Lex_ident_sys_stPKcS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13sp_lex_cursorC2EP3THDPK3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13sp_lex_cursorC2EP3THDPK3LEX
func F__ZN13sp_lex_cursorC2EP3THDPK3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24add_create_index_prepareEP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX24add_create_index_prepareEP11Table_ident
func F__ZN3LEX24add_create_index_prepareEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX16add_create_indexEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX16add_create_indexEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st
func F__ZN3LEX16add_create_indexEN3Key7KeytypeEPK25st_mysql_const_lex_string10ha_key_alg14DDL_options_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
