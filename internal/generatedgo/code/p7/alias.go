package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	_ "unsafe"
)

//go:linkname F___pthread_self_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_self_internal
func F___pthread_self_internal(m *base.Module) int32

//go:linkname F___wasi_clock_time_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_clock_time_get
func F___wasi_clock_time_get(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___wasi_fd_read github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_read
func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_poll_oneoff github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_poll_oneoff
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_sock_set_opt_time github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___wasi_sock_set_opt_time
func F___wasi_sock_set_opt_time(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_futex_wait_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wasilibc_futex_wait_wasix
func F___wasilibc_futex_wait_wasix(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F___wasilibc_futex_wake_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasilibc_futex_wake_wasix
func F___wasilibc_futex_wake_wasix(m *base.Module, l0 int32, l1 int32)

//go:linkname F___timedwait github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___timedwait
func F___timedwait(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___pthread_mutex_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___pthread_mutex_lock
func F___pthread_mutex_lock(m *base.Module, l0 int32) int32

//go:linkname F___wait github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___wait
func F___wait(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lock
func F___lock(m *base.Module, l0 int32)

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___lseek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lseek
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strcpy
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasilibc_nocwd_openat_nomode github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasilibc_nocwd_openat_nomode
func F___wasilibc_nocwd_openat_nomode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_qsort
func F_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F___muloti4 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___muloti4
func F___muloti4(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_rename
func F_rename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strchr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strchr
func F_strchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___fdopen github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___fdopen
func F___fdopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fflush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fflush
func F_fflush(m *base.Module, l0 int32) int32

//go:linkname F_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fclose
func F_fclose(m *base.Module, l0 int32) int32

//go:linkname F___overflow github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___overflow
func F___overflow(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_open github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wrap_open
func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_mmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_mmap
func F___wrap_mmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wrap_munmap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_munmap
func F___wrap_munmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32)

//go:linkname F_logAPIs github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_logAPIs
func F_logAPIs(m *base.Module) int32

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm
func F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm
func F__ZN10__cxxabiv1L24exception_spec_can_catchExPKhhPKNS_16__shim_type_infoEPvP17_Unwind_Exceptionm(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F___cxa_allocate_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_allocate_exception
func F___cxa_allocate_exception(m *base.Module, l0 int32) int32

//go:linkname F___cxa_throw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___cxa_throw
func F___cxa_throw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_end_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___cxa_end_catch
func F___cxa_end_catch(m *base.Module)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_uncaught_exceptions github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_uncaught_exceptions
func F___cxa_uncaught_exceptions(m *base.Module) int32

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

//go:linkname F__ZSt11__terminatePFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt11__terminatePFvvE
func F__ZSt11__terminatePFvvE(m *base.Module, l0 int32)

//go:linkname F__ZSt12__unexpectedPFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZSt12__unexpectedPFvvE
func F__ZSt12__unexpectedPFvvE(m *base.Module, l0 int32)

//go:linkname F__Znwm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Znwm
func F__Znwm(m *base.Module, l0 int32) int32

//go:linkname F__ZnwmRKSt9nothrow_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZnwmRKSt9nothrow_t
func F__ZnwmRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___pthread_cond_timedwait github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_cond_timedwait
func F___pthread_cond_timedwait(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___private_cond_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___private_cond_signal
func F___private_cond_signal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_wait github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pthread_cond_wait
func F_pthread_cond_wait(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___cxa_guard_acquire github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_guard_acquire
func F___cxa_guard_acquire(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_release github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_guard_release
func F___cxa_guard_release(m *base.Module, l0 int32)

//go:linkname F___cxa_guard_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___cxa_guard_abort
func F___cxa_guard_abort(m *base.Module, l0 int32)

//go:linkname F_wmemchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wmemchr
func F_wmemchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___intscan github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___intscan
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F__ZNSt11logic_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt11logic_errorC2EPKc
func F__ZNSt11logic_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__221__throw_runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__221__throw_runtime_errorEPKc
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6resizeEmc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_
func F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__220__throw_system_errorEiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__220__throw_system_errorEiPKc
func F__ZNSt3__220__throw_system_errorEiPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pthread_mutex_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pthread_mutex_init
func F_pthread_mutex_init(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_mutex_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pthread_mutex_destroy
func F_pthread_mutex_destroy(m *base.Module, l0 int32) int32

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

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state4copyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__217__assoc_sub_state4copyEv
func F__ZNSt3__217__assoc_sub_state4copyEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26thread6detachEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__26thread6detachEv
func F__ZNSt3__26thread6detachEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215__thread_structC2Ev
func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variable10notify_oneEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218condition_variable10notify_oneEv
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager4emitE5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager4emitE5Frame
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager12cancelLockedEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager12cancelLockedEi
func F__ZN7Manager12cancelLockedEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pthread_cond_init
func F_pthread_cond_init(m *base.Module, l0 int32) int32

//go:linkname F_my_fcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fcvt
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32

//go:linkname F_d2b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2b
func F_d2b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pow5mult github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pow5mult
func F_pow5mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mult github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mult
func F_mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_multadd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_multadd
func F_multadd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_diff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_diff
func F_diff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strncasecmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_strncasecmp
func F_strncasecmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_int10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_int10_to_str
func F_int10_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_ucs2
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnncollsp_onelevel_ucs2
func F_my_uca_strnncollsp_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnncollsp_nchars_onelevel_ucs2
func F_my_uca_strnncollsp_nchars_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnxfrm_onelevel_ucs2
func F_my_uca_strnxfrm_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_level_booster_simple_prefix_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_level_booster_simple_prefix_cmp
func F_my_uca_level_booster_simple_prefix_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_strnncollsp_onelevel_utf8mb3
func F_my_uca_strnncollsp_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_strnxfrm_onelevel_utf8mb4
func F_my_uca_strnxfrm_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_my_uca_strnncollsp_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_strnncollsp_onelevel_utf32
func F_my_uca_strnncollsp_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnncollsp_nchars_onelevel_utf32
func F_my_uca_strnncollsp_nchars_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_scanner_next_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_utf16
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4
func F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_hash_sort_utf8mb4_nopad github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_sort_utf8mb4_nopad
func F_my_hash_sort_utf8mb4_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_get_err_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_get_err_msg
func F_my_get_err_msg(m *base.Module, l0 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_printv_error github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_printv_error
func F_my_printv_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_convert_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_convert_dirname
func F_convert_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strnmov github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strnmov
func F_strnmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strend github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strend
func F_strend(m *base.Module, l0 int32) int32

//go:linkname F_my_getwd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_getwd
func F_my_getwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_test_if_hard_path github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_test_if_hard_path
func F_test_if_hard_path(m *base.Module, l0 int32) int32

//go:linkname F_is_prefix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_is_prefix
func F_is_prefix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_readlink
func F_my_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_is_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_is_symlink
func F_my_is_symlink(m *base.Module, l0 int32) int32

//go:linkname F_my_realpath github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_realpath
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unpack_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_filename
func F_unpack_filename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_once_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_once_alloc
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_init_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_alloc_root
func F_init_alloc_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_alloc_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_alloc_root
func F_alloc_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_free_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_free_root
func F_free_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F_strdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strdup_root
func F_strdup_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strmake_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake_root
func F_strmake_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_memdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_memdup_root
func F_memdup_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_safe_lexcstrdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_safe_lexcstrdup_root
func F_safe_lexcstrdup_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_lex_string_casedn_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lex_string_casedn_root
func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_set_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_set_dynamic
func F_set_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_mem_root_dynamic_array_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mem_root_dynamic_array_init
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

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

//go:linkname F_my_hash_first_from_hash_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_first_from_hash_value
func F_my_hash_first_from_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_insert
func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strxmov github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_strxmov
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___pthread_once github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_once
func F___pthread_once(m *base.Module)

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_setlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_setlocale
func F_setlocale(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fstat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fstat
func F_fstat(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_get_internal_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_internal_charset
func F_get_internal_charset(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_charset_by_name
func F_get_charset_by_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_escape_string_for_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_escape_string_for_mysql
func F_escape_string_for_mysql(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

//go:linkname F_my_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_malloc
func F_my_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_realloc
func F_my_realloc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_free github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_free
func F_my_free(m *base.Module, l0 int32)

//go:linkname F_my_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_strdup
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_strndup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_strndup
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_xml_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_xml_parse
func F_my_xml_parse(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_xml_parser_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_xml_parser_free
func F_my_xml_parser_free(m *base.Module, l0 int32)

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_vsnprintf
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sscanf
func F_sscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_aes_crypt_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_aes_crypt_init
func F_my_aes_crypt_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_make_salt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_make_salt
func F_make_salt(m *base.Module, l0 int32)

//go:linkname F_sha256_crypt_r github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sha256_crypt_r
func F_sha256_crypt_r(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_CRL_Entry_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CRL_Entry_free
func F_CRL_Entry_free(m *base.Module, l0 int32)

//go:linkname F_BufferLoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BufferLoadCRL
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_LoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_LoadCRL
func F_LoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_InitSSL_Side github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_InitSSL_Side
func F_InitSSL_Side(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_AllocateSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_AllocateSuites
func F_AllocateSuites(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL_Ctx
func F_InitSSL_Ctx(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL_Ctx
func F_FreeSSL_Ctx(m *base.Module, l0 int32)

//go:linkname F_InitSuitesHashSigAlgo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_InitSuitesHashSigAlgo
func F_InitSuitesHashSigAlgo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_RsaVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_RsaVerify
func F_RsaVerify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_EccVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_EccVerify
func F_EccVerify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_DhAgree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DhAgree
func F_DhAgree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_InitHandshakeHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitHandshakeHashes
func F_InitHandshakeHashes(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL
func F_InitSSL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_FreeKey
func F_FreeKey(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_AllocKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocKey
func F_AllocKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeAsyncCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_FreeAsyncCtx
func F_FreeAsyncCtx(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_FreeHandshakeResources github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeHandshakeResources
func F_FreeHandshakeResources(m *base.Module, l0 int32)

//go:linkname F_FreeSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL
func F_FreeSSL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_HashRaw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_HashRaw
func F_HashRaw(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_HashInput github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_HashInput
func F_HashInput(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_EarlySanityCheckMsgReceived github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_EarlySanityCheckMsgReceived
func F_EarlySanityCheckMsgReceived(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_MatchDomainName github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MatchDomainName
func F_MatchDomainName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CheckForAltNames github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CheckForAltNames
func F_CheckForAltNames(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ProcessPeerCerts github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessPeerCerts
func F_ProcessPeerCerts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DoServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_DoServerHello
func F_DoServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DoClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_DoClientHello
func F_DoClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_HashSkeData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_HashSkeData
func F_HashSkeData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_BuildCertHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildCertHashes
func F_BuildCertHashes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ProcessReply github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ProcessReply
func F_ProcessReply(m *base.Module, l0 int32) int32

//go:linkname F_SendChangeCipher github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SendChangeCipher
func F_SendChangeCipher(m *base.Module, l0 int32) int32

//go:linkname F_BuildMessage github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildMessage
func F_BuildMessage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SendCertificate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SendCertificate
func F_SendCertificate(m *base.Module, l0 int32) int32

//go:linkname F_BuildMsgOrHashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildMsgOrHashOutput
func F_BuildMsgOrHashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SendData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendData
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_RetrySendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_RetrySendAlert
func F_RetrySendAlert(m *base.Module, l0 int32) int32

//go:linkname F_GetCipherNameInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetCipherNameInternal
func F_GetCipherNameInternal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetCipherList_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SetCipherList_ex
func F_SetCipherList_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SendServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendServerHello
func F_SendServerHello(m *base.Module, l0 int32) int32

//go:linkname F_SendServerKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SendServerKeyExchange
func F_SendServerKeyExchange(m *base.Module, l0 int32) int32

//go:linkname F_SendServerHelloDone github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendServerHelloDone
func F_SendServerHelloDone(m *base.Module, l0 int32) int32

//go:linkname F_SendHelloRequest github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SendHelloRequest
func F_SendHelloRequest(m *base.Module, l0 int32) int32

//go:linkname F_SetKeysSide github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SetKeysSide
func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_MakeMasterSecret github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MakeMasterSecret
func F_MakeMasterSecret(m *base.Module, l0 int32) int32

//go:linkname F_BuildTlsFinished github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_BuildTlsFinished
func F_BuildTlsFinished(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_CTX_set_groups github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_CTX_set_groups
func F_wolfSSL_CTX_set_groups(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_Write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Write
func F_TLSX_Write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TLSX_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Parse
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_fgets github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fgets
func F_fgets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EVP_CIPHER_CTX_cleanup
func F_wolfSSL_EVP_CIPHER_CTX_cleanup(m *base.Module, l0 int32) int32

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

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_To_Der_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_To_Der_ex
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ECC_populate_EVP_PKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ECC_populate_EVP_PKEY
func F_ECC_populate_EVP_PKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BN_bin2bn github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BN_bin2bn
func F_wolfSSL_BN_bin2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_MD_CTX_copy_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_EVP_MD_CTX_copy_ex
func F_wolfSSL_EVP_MD_CTX_copy_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_EVP_MD_CTX_cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_MD_CTX_cleanup
func F_wolfSSL_EVP_MD_CTX_cleanup(m *base.Module, l0 int32) int32

//go:linkname F_PopulateRSAEvpPkeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_PopulateRSAEvpPkeyDer
func F_PopulateRSAEvpPkeyDer(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EC_KEY_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_LoadDer_ex
func F_wolfSSL_EC_KEY_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_EC_POINT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EC_POINT_free
func F_wolfSSL_EC_POINT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_Init
func F_wolfSSL_Init(m *base.Module) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_CM_VerifyBuffer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CM_VerifyBuffer_ex
func F_CM_VerifyBuffer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_AddSession github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_AddSession
func F_AddSession(m *base.Module, l0 int32)

//go:linkname F_SetupSession github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetupSession
func F_SetupSession(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_free
func F_wolfSSL_X509_free(m *base.Module, l0 int32)

//go:linkname F_add_to_ca_names_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_add_to_ca_names_list
func F_add_to_ca_names_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_NAME_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_copy
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_NAME_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_NAME_dup
func F_wolfSSL_X509_NAME_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BN_rand github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BN_rand
func F_wolfSSL_BN_rand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_INTEGER_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_ASN1_INTEGER_free
func F_wolfSSL_ASN1_INTEGER_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_BIO_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_BIO_gets
func F_wolfSSL_BIO_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2txt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_OBJ_obj2txt
func F_wolfSSL_OBJ_obj2txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2nid github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_OBJ_obj2nid
func F_wolfSSL_OBJ_obj2nid(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_free
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_STRING_canon github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_canon
func F_wolfSSL_ASN1_STRING_canon(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_asn1_type_free_value github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfssl_asn1_type_free_value
func F_wolfssl_asn1_type_free_value(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_der_write_to_bio_as_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_der_write_to_bio_as_pem
func F_der_write_to_bio_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pem_read_bio_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pem_read_bio_key
func F_pem_read_bio_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_BIO_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_read
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_PEM_write_bio_RSAPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_PEM_write_bio_RSAPrivateKey
func F_wolfSSL_PEM_write_bio_RSAPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wolfssl_dhparams_read_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_dhparams_read_pem
func F_wolfssl_dhparams_read_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ECPoint_d2i github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ECPoint_d2i
func F_wolfSSL_ECPoint_d2i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_EC_POINT_point2oct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_POINT_point2oct
func F_wolfSSL_EC_POINT_point2oct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_EC_POINT_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_POINT_copy
func F_wolfSSL_EC_POINT_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_write_mem_ECPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_PEM_write_mem_ECPrivateKey
func F_wolfSSL_PEM_write_mem_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_d2i_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_d2i_PUBKEY
func F_wolfSSL_d2i_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pem_write_data github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_pem_write_data
func F_pem_write_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_BIO_get_len github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_get_len
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_connect
func F_wolfSSL_connect(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CTX_use_certificate_chain_file github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CTX_use_certificate_chain_file
func F_wolfSSL_CTX_use_certificate_chain_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_use_PrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_use_PrivateKey
func F_wolfSSL_use_PrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_use_certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_use_certificate
func F_wolfSSL_use_certificate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_CertSetupCbWrapper github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CertSetupCbWrapper
func F_CertSetupCbWrapper(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_set_accept_state github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_set_accept_state
func F_wolfSSL_set_accept_state(m *base.Module, l0 int32)

//go:linkname F_set_curves_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_set_curves_list
func F_set_curves_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_puts github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_puts
func F_wolfSSL_BIO_puts(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_X509NameHash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_X509NameHash
func F_X509NameHash(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_load_certificate_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_load_certificate_file
func F_wolfSSL_X509_load_certificate_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_STORE_add_cert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_X509_STORE_add_cert
func F_wolfSSL_X509_STORE_add_cert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_read_X509_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_PEM_read_X509_ex
func F_wolfSSL_PEM_read_X509_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_x509_name_entry_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_x509_name_entry_set
func F_wolfssl_x509_name_entry_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wolfSSL_X509_STORE_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_CTX_free
func F_wolfSSL_X509_STORE_CTX_free(m *base.Module, l0 int32)

//go:linkname F_DeriveKeyMsg github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_DeriveKeyMsg
func F_DeriveKeyMsg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SendTls13ClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SendTls13ClientHello
func F_SendTls13ClientHello(m *base.Module, l0 int32) int32

//go:linkname F_DoTls13ServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DoTls13ServerHello
func F_DoTls13ServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DoTls13ClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DoTls13ClientHello
func F_DoTls13ClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DoTls13Finished github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DoTls13Finished
func F_DoTls13Finished(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_SendTls13KeyUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SendTls13KeyUpdate
func F_SendTls13KeyUpdate(m *base.Module, l0 int32) int32

//go:linkname F_SendTls13Certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SendTls13Certificate
func F_SendTls13Certificate(m *base.Module, l0 int32) int32

//go:linkname F_SendTls13CertificateVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SendTls13CertificateVerify
func F_SendTls13CertificateVerify(m *base.Module, l0 int32) int32

//go:linkname F_SendTls13Finished github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SendTls13Finished
func F_SendTls13Finished(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_accept_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_accept_TLSv13
func F_wolfSSL_accept_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_AesCbcEncrypt
func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCtrEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesCtrEncrypt
func F_wc_AesCtrEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesEcbEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesEcbEncrypt
func F_wc_AesEcbEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesGcmDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesGcmDecrypt
func F_wc_AesGcmDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_AesEcbDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesEcbDecrypt
func F_wc_AesEcbDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SizeASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SizeASN_Items
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetASN_Items
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_OidFromId github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_OidFromId
func F_OidFromId(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetLength github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SetLength
func F_SetLength(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetSequence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_SetSequence
func F_SetSequence(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__RsaPrivateKeyDecode github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__RsaPrivateKeyDecode
func F__RsaPrivateKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DecodeAsymKey_Assign github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeAsymKey_Assign
func F_DecodeAsymKey_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_FreeAltNames github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_FreeAltNames
func F_FreeAltNames(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeNameSubtrees github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeNameSubtrees
func F_FreeNameSubtrees(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_GetFormattedTime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetFormattedTime_ex
func F_GetFormattedTime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Time github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Time
func F_wc_Time(m *base.Module, l0 int32) int64

//go:linkname F_DecodeCertInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DecodeCertInternal
func F_DecodeCertInternal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_EncodeSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_EncodeSignature
func F_wc_EncodeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CheckCertSignature_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_CheckCertSignature_ex
func F_CheckCertSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_EncodeName github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_EncodeName
func F_EncodeName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AddSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AddSignature
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MakeSignature
func F_MakeSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_DoBase64_Encode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_DoBase64_Encode
func F_DoBase64_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Des_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Des_CbcDecrypt
func F_wc_Des_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des3_CbcEncrypt
func F_wc_Des3_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Des3_CbcDecrypt
func F_wc_Des3_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pow github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pow
func F_pow(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F_wc_InitDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitDhKey
func F_wc_InitDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_FreeDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_FreeDhKey
func F_wc_FreeDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_DhGenerateKeyPair github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_DhGenerateKeyPair
func F_wc_DhGenerateKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__DhSetKey
func F__DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_DhSetKey
func F_wc_DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_new_point github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_new_point
func F_wc_ecc_new_point(m *base.Module) int32

//go:linkname F_wc_ecc_del_point github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_del_point
func F_wc_ecc_del_point(m *base.Module, l0 int32)

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_shared_secret github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_shared_secret
func F_wc_ecc_shared_secret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_curve_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_curve_free
func F_wc_ecc_curve_free(m *base.Module, l0 int32)

//go:linkname F__ecc_make_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ecc_make_key_ex
func F__ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_make_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_make_key_ex
func F_wc_ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_verify_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_verify_hash
func F_wc_ecc_verify_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_verify_hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_verify_hash_ex
func F_wc_ecc_verify_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_export_x963 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_export_x963
func F_wc_ecc_export_x963(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_import_x963_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_import_x963_ex2
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_verify_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ed25519_verify_msg
func F_wc_ed25519_verify_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ed25519_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_check_key
func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ed25519_import_private_only github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ed25519_import_private_only
func F_wc_ed25519_import_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fe_sq github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fe_sq
func F_fe_sq(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fe_add
func F_fe_add(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fe_sub
func F_fe_sub(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fe_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_copy
func F_fe_copy(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_sq2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_fe_sq2
func F_fe_sq2(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ge_compress_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ge_compress_key
func F_ge_compress_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ge_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_tobytes
func F_ge_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ge_scalarmult_base github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_scalarmult_base
func F_ge_scalarmult_base(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_HmacFree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_HmacFree
func F_wc_HmacFree(m *base.Module, l0 int32)

//go:linkname F_wc_HmacFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HmacFinal
func F_wc_HmacFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_HKDF_Expand_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Expand_ex
func F_wc_HKDF_Expand_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F_wc_InitMd5 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_InitMd5
func F_wc_InitMd5(m *base.Module, l0 int32) int32

//go:linkname F_wc_Md5Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Copy
func F_wc_Md5Copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PKCS12_free
func F_wc_PKCS12_free(m *base.Module, l0 int32)

//go:linkname F_wc_PKCS12_create_mac github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_PKCS12_create_mac
func F_wc_PKCS12_create_mac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_GetSafeContent github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_GetSafeContent
func F_GetSafeContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_PKCS12_shroud_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PKCS12_shroud_key
func F_wc_PKCS12_shroud_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_PKCS12_encrypt_content github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PKCS12_encrypt_content
func F_wc_PKCS12_encrypt_content(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_PBKDF2_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_PBKDF2_ex
func F_wc_PBKDF2_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__InitRng
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_HealthTest_ex_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RNG_HealthTest_ex_internal
func F_wc_RNG_HealthTest_ex_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_FreeRsaKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_FreeRsaKey
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_RsaUnPad_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_RsaUnPad_ex
func F_wc_RsaUnPad_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_wc_RsaFunction_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaFunction_ex
func F_wc_RsaFunction_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_RsaPrivateDecryptInline github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_RsaPrivateDecryptInline
func F_wc_RsaPrivateDecryptInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_RsaSSL_VerifyInline github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_VerifyInline
func F_wc_RsaSSL_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_RsaSSL_Verify_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_RsaSSL_Verify_ex
func F_wc_RsaSSL_Verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaPSS_VerifyInline github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_RsaPSS_VerifyInline
func F_wc_RsaPSS_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaPSS_Verify_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaPSS_Verify_ex
func F_wc_RsaPSS_Verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ShaCopy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ShaCopy
func F_wc_ShaCopy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha256_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitSha256_ex
func F_wc_InitSha256_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha256Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha256Update
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha256Final
func F_wc_Sha256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Sha256Final
func F_Sha256Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha224_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha224_ex
func F_wc_InitSha224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha224Final
func F_wc_Sha224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha256GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha256GetHash
func F_wc_Sha256GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha512_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitSha512_ex
func F_wc_InitSha512_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitSha512_224_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_InitSha512_224_ex
func F_wc_InitSha512_224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Update
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Final
func F_wc_Sha512Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Sha512Final
func F_Sha512Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitSha512_1
func F_wc_InitSha512_1(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512Free
func F_wc_Sha512Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha384_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitSha384_ex
func F_wc_InitSha384_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitSha384 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha384
func F_wc_InitSha384(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Copy
func F_wc_Sha512Copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha512_224Final
func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512_224Free
func F_wc_Sha512_224Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha512_256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha512_256Final
func F_wc_Sha512_256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha384GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha384GetHash
func F_wc_Sha384GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Poly1305Final
func F_wc_Poly1305Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305Update github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Poly1305Update
func F_wc_Poly1305Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Poly1305_Pad github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Poly1305_Pad
func F_wc_Poly1305_Pad(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_HashGetDigestSize github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashGetDigestSize
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Hash_ex
func F_wc_Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Hash
func F_wc_Hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PRF github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_PRF
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_PRF_TLSv1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PRF_TLSv1
func F_wc_PRF_TLSv1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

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

//go:linkname F__sp_div github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_div
func F__sp_div(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mul
func F__sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mulmod
func F__sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_invmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_invmod
func F_sp_invmod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_invmod_mont_ct github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_invmod_mont_ct
func F_sp_invmod_mont_ct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_sqr
func F__sp_sqr(m *base.Module, l0 int32, l1 int32)

//go:linkname F__sp_mont_red github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_mont_red
func F__sp_mont_red(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__sp_exptmod_ex
func F__sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_sqrmod github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_sqrmod
func F_sp_sqrmod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_exptmod github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_exptmod
func F_sp_exptmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_sp_prime_is_prime github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_prime_is_prime
func F_sp_prime_is_prime(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_gcd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_gcd
func F_sp_gcd(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_2048_mul_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_mul_36
func F_sp_2048_mul_36(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_mod_exp_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_2048_mod_exp_36
func F_sp_2048_mod_exp_36(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_2048_mod_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_2048_mod_36
func F_sp_2048_mod_36(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F_sp_3072_sqr_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sqr_56
func F_sp_3072_sqr_56(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_3072_sub_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sub_112
func F_sp_3072_sub_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_add_112
func F_sp_3072_add_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_224 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_norm_224
func F_sp_3072_norm_224(m *base.Module, l0 int32)

//go:linkname F_sp_3072_mul_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_3072_mul_56
func F_sp_3072_mul_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mul_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_4096_mul_162
func F_sp_4096_mul_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mont_reduce_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mont_reduce_162
func F_sp_4096_mont_reduce_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_sqr_27 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_4096_sqr_27
func F_sp_4096_sqr_27(m *base.Module, l0 int32, l1 int32)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_json_handle_esc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_handle_esc
func F_json_handle_esc(m *base.Module, l0 int32) int32

//go:linkname F_json_read_keyname_chr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_read_keyname_chr
func F_json_read_keyname_chr(m *base.Module, l0 int32) int32

//go:linkname F_json_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_read_value
func F_json_read_value(m *base.Module, l0 int32) int32

//go:linkname F_json_scan_next github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_scan_next
func F_json_scan_next(m *base.Module, l0 int32) int32

//go:linkname F_json_skip_to_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_skip_to_level
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_array_and_count github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_skip_array_and_count
func F_json_skip_array_and_count(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_skip_key
func F_json_skip_key(m *base.Module, l0 int32) int32

//go:linkname F_json_key_matches github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_key_matches
func F_json_key_matches(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_find_path github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_find_path
func F_json_find_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_get_object_nkey github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_get_object_nkey
func F_json_get_object_nkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_strrchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strrchr
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_putchar github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_putchar
func F_putchar(m *base.Module)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_find_type_eol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_type_eol
func F_find_type_eol(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_getopt_ll_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_ll_limit_value
func F_getopt_ll_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_getopt_ull_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_getopt_ull_limit_value
func F_getopt_ull_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_getopt_double_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_double_limit_value
func F_getopt_double_limit_value(m *base.Module, l0 float64, l1 int32, l2 int32) float64

//go:linkname F_my_multi_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_multi_malloc_large github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc_large
func F_my_multi_malloc_large(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_seek
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64

//go:linkname F_my_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_write
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_chsize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_chsize
func F_my_chsize(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_my_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_delete
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__my_b_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_write
func F__my_b_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_list_add github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_add
func F_list_add(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_init_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_init_tree
func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_tree_element github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_delete_tree_element
func F_delete_tree_element(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_reset_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_reset_tree
func F_reset_tree(m *base.Module, l0 int32)

//go:linkname F_tree_search_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tree_search_key
func F_tree_search_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_unreg_request_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unreg_request_1
func F_unreg_request_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_end_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_key_cache
func F_end_key_cache(m *base.Module, l0 int32)

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_simple_key_cache_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_simple_key_cache_write
func F_simple_key_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_flush_cached_blocks_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_flush_cached_blocks_1
func F_flush_cached_blocks_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_dispose
func F__mi_dispose(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__mi_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_new
func F__mi_new(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_check_index
func F__mi_check_index(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_search
func F__mi_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_kpointer
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__mi_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_get_last_key
func F__mi_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_queue
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_reinit_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_reinit_queue
func F_reinit_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_delete_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_queue
func F_delete_queue(m *base.Module, l0 int32)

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

//go:linkname F__mi_pack_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_pack_key
func F__mi_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mi_check_index_tuple_real github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_check_index_tuple_real
func F_mi_check_index_tuple_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_munmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_munmap_file
func F_mi_munmap_file(m *base.Module, l0 int32)

//go:linkname F__mi_find_writepos github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_find_writepos
func F__mi_find_writepos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_write_part_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_write_part_record
func F__mi_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__myisam_log_command github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__myisam_log_command
func F__myisam_log_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__mi_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_ck_delete
func F__mi_ck_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_ft_parse
func F__mi_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_is_stopword github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_is_stopword
func F_is_stopword(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ft_parse_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ft_parse_init
func F_ft_parse_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ftparser_call_initializer
func F_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_readinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_readinfo
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_mark_file_changed
func F__mi_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_find_longest_bitstream_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_find_longest_bitstream_1
func F_find_longest_bitstream_1(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_make_quick_table_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_make_quick_table_1
func F_make_quick_table_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rtree_set_key_mbr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_rtree_set_key_mbr
func F_rtree_set_key_mbr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_rtree_find_first github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_rtree_find_first
func F_rtree_find_first(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_read github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_state_info_read
func F_mi_state_info_read(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_print_key
func F__mi_print_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_b_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_gets
func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rprev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_rprev
func F_mi_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sort_key_write_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sort_key_write_1
func F_sort_key_write_1(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sort_insert_key_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_insert_key_1
func F_sort_insert_key_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_sort_ft_buf_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sort_ft_buf_flush
func F_sort_ft_buf_flush(m *base.Module, l0 int32) int32

//go:linkname F__mi_search_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_search_pos
func F__mi_search_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) float64

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj
func F__Z12table2myisamP5TABLEPP12st_mi_keydefPP12st_columndefPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_dynarray_lvalue github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lf_dynarray_lvalue
func F_lf_dynarray_lvalue(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_pinbox_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_lf_pinbox_free
func F_lf_pinbox_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_hash_search_using_hash_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_lf_hash_search_using_hash_value
func F_lf_hash_search_using_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_lf_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_hash_search
func F_lf_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_ft_linearize github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_ft_linearize
func F_maria_ft_linearize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_initializer
func F_maria_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_ftparser_call_deinitializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_deinitializer
func F_maria_ftparser_call_deinitializer(m *base.Module, l0 int32)

//go:linkname F_trnman_end_trn github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_trnman_end_trn
func F_trnman_end_trn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_find_block github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_find_block
func F_find_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_make_lock_and_pin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_lock_and_pin
func F_make_lock_and_pin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_read_block github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_read_block
func F_read_block(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ma_pack_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_pack_rec_unpack
func F__ma_pack_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ma_unmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unmap_file
func F__ma_unmap_file(m *base.Module, l0 int32)

//go:linkname F_maria_close github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_close
func F_maria_close(m *base.Module, l0 int32) int32

//go:linkname F_free_maria_share github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_free_maria_share
func F_free_maria_share(m *base.Module, l0 int32)

//go:linkname F__ma_remove_not_visible_states_with_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_remove_not_visible_states_with_lock
func F__ma_remove_not_visible_states_with_lock(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_reset_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_reset_state
func F__ma_reset_state(m *base.Module, l0 int32)

//go:linkname F__ma_set_share_data_file_length github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_share_data_file_length
func F__ma_set_share_data_file_length(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_ma_control_file_write_and_force github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_control_file_write_and_force
func F_ma_control_file_write_and_force(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_bitmap_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_flush
func F__ma_bitmap_flush(m *base.Module, l0 int32) int32

//go:linkname F__ma_bitmap_flush_all github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_bitmap_flush_all
func F__ma_bitmap_flush_all(m *base.Module, l0 int32) int32

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_get_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_bitmap_get_page_bits
func F__ma_bitmap_get_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_set github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_set
func F__ma_bitmap_set(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ma_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_index
func F__ma_check_index(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_search
func F__ma_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_dpointer
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_search_next
func F__ma_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_search_first github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_search_first
func F__ma_search_first(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ck_delete
func F__ma_ck_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_ft_parse
func F__ma_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_ck_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_ck_write_btree
func F__ma_ck_write_btree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_w_search_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_w_search_2
func F_w_search_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_enlarge_root
func F__ma_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_write_undo_key_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_undo_key_insert
func F__ma_write_undo_key_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_maria_rtree_insert_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_rtree_insert_level
func F_maria_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_write_clr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_clr
func F__ma_write_clr(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_calc_record_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_calc_record_size
func F_calc_record_size(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_write_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_write_block_record
func F_write_block_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F_extend_area_on_page github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_extend_area_on_page
func F_extend_area_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_free_full_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_free_full_pages
func F_free_full_pages(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_read_block_record2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_read_block_record2
func F__ma_read_block_record2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_read_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_read_block_record
func F__ma_read_block_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_scan_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_scan_block_record
func F__ma_scan_block_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_extent_to_bitmap_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_extent_to_bitmap_blocks
func F_extent_to_bitmap_blocks(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_translog_first_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_translog_first_file
func F_translog_first_file(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_check_sector_protection github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_check_sector_protection
func F_translog_check_sector_protection(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_check_skipped_lsn github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_check_skipped_lsn
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F__ma_initialize_data_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_initialize_data_file
func F__ma_initialize_data_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_update_state_lsns github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_update_state_lsns
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed
func F__ma_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F_ma_crypt_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ma_crypt_free
func F_ma_crypt_free(m *base.Module, l0 int32)

//go:linkname F_ma_crypt_read github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ma_crypt_read
func F_ma_crypt_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_scan github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_scan
func F_maria_scan(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_open github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_open
func F_maria_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_set_data_pagecache_callbacks github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_set_data_pagecache_callbacks
func F__ma_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32)

//go:linkname F_maria_enable_indexes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_enable_indexes
func F_maria_enable_indexes(m *base.Module, l0 int32) int32

//go:linkname F__ma_dynmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_dynmap_file
func F__ma_dynmap_file(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ma_rec_check github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_rec_check
func F__ma_rec_check(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_read_key_record github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_read_key_record
func F__ma_read_key_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_put_key_in_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_put_key_in_record
func F__ma_put_key_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_sync_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_sync_table_files
func F__ma_sync_table_files(m *base.Module, l0 int32) int32

//go:linkname F__ma_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_print_error
func F__ma_print_error(m *base.Module, l0 int32)

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_update_tmp_file_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_update_tmp_file_size
func F__ma_update_tmp_file_size(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_maria_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_rkey
func F_maria_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ma_yield_and_check_if_killed github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_yield_and_check_if_killed
func F_ma_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_delete_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_delete_table
func F_maria_delete_table(m *base.Module, l0 int32) int32

//go:linkname F_maria_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_rename
func F_maria_rename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_mkdir github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_mkdir
func F_my_mkdir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ma_tmp_disable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_tmp_disable_logging_for_table
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_reenable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_reenable_logging_for_table
func F__ma_reenable_logging_for_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F_chk_index_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_chk_index_2
func F_chk_index_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_sort_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_sort_write_record
func F__ma_sort_write_record(m *base.Module, l0 int32) int32

//go:linkname F_sort_insert_key_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sort_insert_key_2
func F_sort_insert_key_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_flush_pending_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_flush_pending_blocks
func F__ma_flush_pending_blocks(m *base.Module, l0 int32) int32

//go:linkname F_maria_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_update_state_info
func F_maria_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ma_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ma_commit
func F_ma_commit(m *base.Module, l0 int32) int32

//go:linkname F__ft2_search_no_lock_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ft2_search_no_lock_2
func F__ft2_search_no_lock_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_killed_ptr
func F__ma_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F__ma_report_progress github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_report_progress
func F__ma_report_progress(m *base.Module, l0 int32, l1 int64, l2 int64)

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

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPwLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPwLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPwLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPlLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPlLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPlLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__ZN6StringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6StringD2Ev
func F__ZN6StringD2Ev(m *base.Module, l0 int32)

//go:linkname F_json_unescape_json github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_unescape_json
func F_json_unescape_json(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17free_embedded_thdP8st_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17free_embedded_thdP8st_mysql
func F__ZL17free_embedded_thdP8st_mysql(m *base.Module, l0 int32)

//go:linkname F__ZN13Protocol_textD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Protocol_textD2Ev
func F__ZN13Protocol_textD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__210unique_ptrINS_11__hash_nodeINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEEPvEENS_22__hash_node_destructorINS_9allocatorISC_EEEEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_11__hash_nodeINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEEPvEENS_22__hash_node_destructorINS_9allocatorISC_EEEEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_11__hash_nodeINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEEPvEENS_22__hash_node_destructorINS_9allocatorISC_EEEEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sprintf
func F_sprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___fopen_rb_ca github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___fopen_rb_ca
func F___fopen_rb_ca(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___lookup_ipliteral github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___lookup_ipliteral
func F___lookup_ipliteral(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___fclose_ca github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___fclose_ca
func F___fclose_ca(m *base.Module, l0 int32)

//go:linkname F_vio_read github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_vio_read
func F_vio_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_find_body github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_body
func F_find_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_str_to_datetime_or_date_or_time_body github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_str_to_datetime_or_date_or_time_body
func F_str_to_datetime_or_date_or_time_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_datetime_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_datetime_to_str
func F_my_datetime_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_mysql_query github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mysql_query
func F_mysql_query(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mbsrtowcs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mbsrtowcs
func F_mbsrtowcs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_set_mysql_extended_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_set_mysql_extended_error
func F_set_mysql_extended_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_cli_safe_read_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_cli_safe_read_reallen
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_end_server github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_server
func F_end_server(m *base.Module, l0 int32)

//go:linkname F_free_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_free_rows
func F_free_rows(m *base.Module, l0 int32)

//go:linkname F_mysql_reconnect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mysql_reconnect
func F_mysql_reconnect(m *base.Module, l0 int32) int32

//go:linkname F_free_old_query github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_free_old_query
func F_free_old_query(m *base.Module, l0 int32)

//go:linkname F_unpack_fields github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_fields
func F_unpack_fields(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_cli_read_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_cli_read_rows
func F_cli_read_rows(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_close_free_options github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mysql_close_free_options
func F_mysql_close_free_options(m *base.Module, l0 int32)

//go:linkname F_decimal_is_zero github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal_is_zero
func F_decimal_is_zero(m *base.Module, l0 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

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

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st
func F__ZN5Field19load_data_set_valueEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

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

//go:linkname F__ZN5Field16create_tmp_fieldEP11st_mem_rootP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field16create_tmp_fieldEP11st_mem_rootP5TABLEb
func F__ZN5Field16create_tmp_fieldEP11st_mem_rootP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Field_decimal8overflowEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Field_decimal8overflowEb
func F__ZN13Field_decimal8overflowEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Field_int17val_str_from_longEP6Stringjil github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Field_int17val_str_from_longEP6Stringjil
func F__ZN9Field_int17val_str_from_longEP6Stringjil(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11Field_short5storeExb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Field_short5storeExb
func F__ZN11Field_short5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN11Field_float5storeEd github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Field_float5storeEd
func F__ZN11Field_float5storeEd(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE
func F__ZN4TimeC2EP3THDPiRK4Sec9RKNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj
func F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Field_blob10get_lengthEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Field_blob10get_lengthEPKhj
func F__ZNK10Field_blob10get_lengthEPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Field_blob5storeEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Field_blob5storeEPKcmPK15charset_info_st
func F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK9Field_num6eq_defEPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Field_num6eq_defEPK5Field
func F__ZNK9Field_num6eq_defEPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition19fix_attributes_realEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Column_definition19fix_attributes_realEj
func F__ZN17Column_definition19fix_attributes_realEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition5checkEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition5checkEP3THD
func F__ZN17Column_definition5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5Field26register_field_in_read_mapEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field26register_field_in_read_mapEv
func F__ZN5Field26register_field_in_read_mapEv(m *base.Module, l0 int32)

//go:linkname F__ZN5Field20print_key_part_valueEP6StringPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field20print_key_part_valueEP6StringPKhj
func F__ZN5Field20print_key_part_valueEP6StringPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17set_field_to_nullP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17set_field_to_nullP5Field
func F__Z17set_field_to_nullP5Field(m *base.Module, l0 int32) int32

//go:linkname F__ZNK5Field23get_identical_copy_funcEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK5Field23get_identical_copy_funcEv
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32

//go:linkname F_adler32 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_adler32
func F_adler32(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__tr_flush_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__tr_flush_bits
func F__tr_flush_bits(m *base.Module, l0 int32)

//go:linkname F__tr_flush_block github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__tr_flush_block
func F__tr_flush_block(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_deflateInit2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateInit2_
func F_deflateInit2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_deflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateEnd
func F_deflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_deflateReset github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_deflateReset
func F_deflateReset(m *base.Module, l0 int32) int32

//go:linkname F_fill_window github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fill_window
func F_fill_window(m *base.Module, l0 int32)

//go:linkname F_deflate_stored github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_deflate_stored
func F_deflate_stored(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateInit_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_inflateInit_
func F_inflateInit_(m *base.Module, l0 int32) int32

//go:linkname F_inflate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_inflate
func F_inflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_inflateEnd
func F_inflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_
func F__Z19filesort_use_addonsP5TABLEjPjS1_S1_S1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i
func F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN12ha_partition13read_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition13read_par_fileEPKc
func F__ZN12ha_partition13read_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partitionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partitionD2Ev
func F__ZN12ha_partitionD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition20initialize_partitionEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition20initialize_partitionEP11st_mem_root
func F__ZN12ha_partition20initialize_partitionEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition18re_create_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition18re_create_par_fileEPKc
func F__ZN12ha_partition18re_create_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition19get_def_part_engineEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition19get_def_part_engineEPKc
func F__ZN12ha_partition19get_def_part_engineEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton
func F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element
func F__ZN12ha_partition26set_up_table_before_createEP5TABLEPKcP14HA_CREATE_INFOP17partition_element(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj
func F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ha_partition4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition4infoEj
func F__ZN12ha_partition4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition22start_part_bulk_insertEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition22start_part_bulk_insertEP3THDj
func F__ZN12ha_partition22start_part_bulk_insertEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12ha_partition28set_auto_increment_if_higherEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition28set_auto_increment_if_higherEP5Field
func F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ha_partition21check_parallel_searchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition21check_parallel_searchEv
func F__ZN12ha_partition21check_parallel_searchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition15handle_pre_scanEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition15handle_pre_scanEbb
func F__ZN12ha_partition15handle_pre_scanEbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition22can_skip_merging_scansEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition22can_skip_merging_scansEv
func F__ZN12ha_partition22can_skip_merging_scansEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb
func F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb
func F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12ha_partition17common_first_lastEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition17common_first_lastEPh
func F__ZN12ha_partition17common_first_lastEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition21handle_unordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition21handle_unordered_nextEPhb
func F__ZN12ha_partition21handle_unordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv
func F__ZN12ha_partition26multi_range_key_create_keyEP15st_range_seq_ifPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21ha_default_handlertonP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21ha_default_handlertonP3THD
func F__Z21ha_default_handlertonP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28ha_commit_checkpoint_requestPvPFvS_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28ha_commit_checkpoint_requestPvPFvS_E
func F__Z28ha_commit_checkpoint_requestPvPFvS_E(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17ha_rollback_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ha_rollback_transP3THDb
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb
func F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer
func F__ZNK7handler22get_canonical_filenameERK11Lex_cstringP17Table_path_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc
func F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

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

//go:linkname F__ZN7handler14ha_index_firstEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler14ha_index_firstEPh
func F__ZN7handler14ha_index_firstEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_index_lastEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler13ha_index_lastEPh
func F__ZN7handler13ha_index_lastEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_index_next_sameEPhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler18ha_index_next_sameEPhPKhj
func F__ZN7handler18ha_index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler22ha_rnd_init_with_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler22ha_rnd_init_with_errorEb
func F__ZN7handler22ha_rnd_init_with_errorEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler11print_errorEim github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler11print_errorEim
func F__ZN7handler11print_errorEim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt
func F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler12delete_tableEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler12delete_tableEPKc
func F__ZN7handler12delete_tableEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler12rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12rename_tableEPKcS1_
func F__ZN7handler12rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler18ha_end_bulk_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler18ha_end_bulk_insertEv
func F__ZN7handler18ha_end_bulk_insertEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler19ha_check_and_repairEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler19ha_check_and_repairEP3THD
func F__ZN7handler19ha_check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb
func F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb
func F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO
func F__ZN7handler9ha_createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler18index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler18index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler18index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler12ha_write_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12ha_write_rowEPKh
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler21ha_direct_update_rowsEPyS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler21ha_direct_update_rowsEPyS0_
func F__ZN7handler21ha_direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db
func F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15inc_host_errorsPKcP11Host_errors github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15inc_host_errorsPKcP11Host_errors
func F__Z15inc_host_errorsPKcP11Host_errors(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pcre2_match_data_free_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pcre2_match_data_free_8
func F_pcre2_match_data_free_8(m *base.Module, l0 int32)

//go:linkname F_set_table_bit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_set_table_bit
func F_set_table_bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_pcre2_code_free_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pcre2_code_free_8
func F_pcre2_code_free_8(m *base.Module, l0 int32)

//go:linkname F_init_dynamic_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_init_dynamic_string
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_dynstr_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dynstr_realloc
func F_dynstr_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynstr_append github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_dynstr_append
func F_dynstr_append(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynstr_append_mem github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dynstr_append_mem
func F_dynstr_append_mem(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_dynstr_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynstr_free
func F_dynstr_free(m *base.Module, l0 int32)

//go:linkname F_data_store github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_data_store
func F_data_store(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_dynamic_column_get_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynamic_column_get_internal
func F_dynamic_column_get_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_
func F__ZN14Arg_comparator12set_cmp_funcEP3THDP16Item_func_or_sumPK12Type_handlerPP4ItemS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN28Predicant_to_list_comparator17alloc_comparatorsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN28Predicant_to_list_comparator17alloc_comparatorsEP3THDj
func F__ZN28Predicant_to_list_comparator17alloc_comparatorsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti
func F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_
func F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10Item_equal8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_equal8containsEP5Field
func F__ZN10Item_equal8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_equal9get_firstEP13st_join_tableP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_equal9get_firstEP13st_join_tableP4Item
func F__ZN10Item_equal9get_firstEP13st_join_tableP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item20val_decimal_from_intEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4Item20val_decimal_from_intEP10my_decimal
func F__ZN4Item20val_decimal_from_intEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb
func F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine
func F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_name_constC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_name_constC2EP3THDP4ItemS3_
func F__ZN15Item_name_constC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t
func F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL17my_coll_agg_errorPP4ItemjPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17my_coll_agg_errorPP4ItemjPKci
func F__ZL17my_coll_agg_errorPP4ItemjPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name
func F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string
func F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field7val_intEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field7val_intEv
func F__ZN10Item_field7val_intEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN10Item_field10val_nativeEP3THDP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field10val_nativeEP3THDP6Native
func F__ZN10Item_field10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_param11sync_clonesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_param11sync_clonesEv
func F__ZN10Item_param11sync_clonesEv(m *base.Module, l0 int32)

//go:linkname F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_
func F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes
func F__ZNK10Item_param6PValue7val_intEPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes
func F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item13save_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item13save_in_fieldEP5Fieldb
func F__ZN4Item13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string10append_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string10append_hexEPKcj
func F__ZN13Binary_string10append_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_
func F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN18Item_default_value9tie_fieldEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Item_default_value9tie_fieldEP3THD
func F__ZN18Item_default_value9tie_fieldEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item
func F__Z24stored_field_cmp_to_itemP3THDP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_crc32c github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_crc32c
func F_my_crc32c(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___rem_pio2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___rem_pio2
func F___rem_pio2(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F___sin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___sin
func F___sin(m *base.Module, l0 float64, l1 float64, l2 int32) float64

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_argsC2EP3THDPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_argsC2EP3THDPKS_
func F__ZN9Item_argsC2EP3THDPKS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_intEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func35check_argument_types_can_return_intEjj
func F__ZNK9Item_func35check_argument_types_can_return_intEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func36check_argument_types_can_return_textEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func36check_argument_types_can_return_textEjj
func F__ZNK9Item_func36check_argument_types_can_return_textEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func20eval_not_null_tablesEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_func20eval_not_null_tablesEPv
func F__ZN9Item_func20eval_not_null_tablesEPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type
func F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE
func F__ZNK9Item_func2eqEPK4ItemRKNS0_9Eq_configE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj
func F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Item_real_typecast22val_real_with_truncateEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_real_typecast22val_real_with_truncateEd
func F__ZN18Item_real_typecast22val_real_with_truncateEd(m *base.Module, l0 int32, l1 float64) float64

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK14user_var_entry7val_strEPbP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK14user_var_entry7val_strEPbP6Stringj
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN22Item_func_set_user_var5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_set_user_var5checkEb
func F__ZN22Item_func_set_user_var5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_set_user_var6updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var6updateEv
func F__ZN22Item_func_set_user_var6updateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb
func F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32

//go:linkname F__ZN16Item_func_buffer11Transporter8completeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Item_func_buffer11Transporter8completeEv
func F__ZN16Item_func_buffer11Transporter8completeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relD2Ev
func F__ZN29Item_func_spatial_precise_relD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Item_func_distanceD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_func_distanceD2Ev
func F__ZN18Item_func_distanceD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5imbueERKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__28ios_base5imbueERKNS_6localeE
func F__ZNSt3__28ios_base5imbueERKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__215__throw_failureB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__throw_failureB8ne200100EPKc
func F__ZNSt3__215__throw_failureB8ne200100EPKc(m *base.Module)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base4initEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base4initEPv
func F__ZNSt3__28ios_base4initEPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F___strftime_l github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___strftime_l
func F___strftime_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji
func F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw
func F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz
func F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE
func F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz
func F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE
func F__ZNSt3__29__num_putIcE23__widen_and_group_floatEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__211__money_getIcE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_SF_Ri github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__211__money_getIcE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_SF_Ri
func F__ZNSt3__211__money_getIcE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERcS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEESF_SF_SF_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)

//go:linkname F__ZNSt3__219__double_or_nothingB8ne200100IcEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__219__double_or_nothingB8ne200100IcEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_
func F__ZNSt3__219__double_or_nothingB8ne200100IcEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__211__money_getIwE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_SJ_Ri github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__money_getIwE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_SJ_Ri
func F__ZNSt3__211__money_getIwE13__gather_infoEbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_SJ_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)

//go:linkname F__ZNSt3__219__double_or_nothingB8ne200100IwEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__219__double_or_nothingB8ne200100IwEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_
func F__ZNSt3__219__double_or_nothingB8ne200100IwEEvRNS_10unique_ptrIT_PFvPvEEERPS2_S9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri
func F__ZNSt3__211__money_putIwE13__gather_infoEbbRKNS_6localeERNS_10money_base7patternERwS8_RNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERNS9_IwNSA_IwEENSC_IwEEEESJ_Ri(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)

//go:linkname F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i
func F__ZNSt3__211__money_putIwE8__formatEPwRS2_S3_jPKwS5_RKNS_5ctypeIwEEbRKNS_10money_base7patternEwwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEERKNSE_IwNSF_IwEENSH_IwEEEESQ_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32)

//go:linkname F__ZNSt3__26locale5__impC2Em github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__impC2Em
func F__ZNSt3__26locale5__impC2Em(m *base.Module)

//go:linkname F__ZNSt3__217moneypunct_bynameIcLb1EE4initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__217moneypunct_bynameIcLb1EE4initEPKc
func F__ZNSt3__217moneypunct_bynameIcLb1EE4initEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26localeC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC2Ev
func F__ZNSt3__26localeC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeaSERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26localeaSERKS0_
func F__ZNSt3__26localeaSERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__214collate_bynameIcED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__214collate_bynameIcED2Ev
func F__ZNSt3__214collate_bynameIcED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct
func F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_
func F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_processblock_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_processblock_1
func F_processblock_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb
func F__ZN24Item_func_regexp_replace16val_str_internalEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_substr18fix_length_and_decEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_func_substr18fix_length_and_decEP3THD
func F__ZN16Item_func_substr18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Item_func_encode4seedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_func_encode4seedEv
func F__ZN16Item_func_encode4seedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type
func F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE
func F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14check_sum_funcEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14check_sum_funcEP3THDPP4Item
func F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum7cleanupEv
func F__ZN8Item_sum7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_
func F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11Item_sum_spC2EP3THDP23Name_resolution_contextP7sp_nameP7sp_headR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Item_sum_spC2EP3THDP23Name_resolution_contextP7sp_nameP7sp_headR4ListI4ItemE
func F__ZN11Item_sum_spC2EP3THDP23Name_resolution_contextP7sp_nameP7sp_headR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN12Item_sum_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Item_sum_sumC2EP3THDPS_
func F__ZN12Item_sum_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Aggregator_distinctD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Aggregator_distinctD2Ev
func F__ZN19Aggregator_distinctD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Item_func_group_concatD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Item_func_group_concatD2Ev
func F__ZN22Item_func_group_concatD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_
func F__ZN18Item_char_typecast24val_str_generic_finalizeEP6StringS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_func_to_dateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Item_func_to_dateD2Ev
func F__ZN17Item_func_to_dateD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_
func F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_
func F__ZN16Parser_templates11TokenChoiceI6ParserNS1_20Integer_element_condEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_xml_str_func3XML5parseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Item_xml_str_func3XML5parseEv
func F__ZN17Item_xml_str_func3XML5parseEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_xml_str_funcD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_xml_str_funcD2Ev
func F__ZN17Item_xml_str_funcD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL56my_xpath_parse_AxisSpecifier_NodeTest_opt_Predicate_listP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL56my_xpath_parse_AxisSpecifier_NodeTest_opt_Predicate_listP11my_xpath_st
func F__ZL56my_xpath_parse_AxisSpecifier_NodeTest_opt_Predicate_listP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st
func F__ZL30my_xpath_parse_AbbreviatedStepP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F_json_norm_value_init github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_norm_value_init
func F_json_norm_value_init(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi
func F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN28Item_func_json_contains_pathD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN28Item_func_json_contains_pathD2Ev
func F__ZN28Item_func_json_contains_pathD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN20Item_func_json_array18fix_length_and_decEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Item_func_json_array18fix_length_and_decEP3THD
func F__ZN20Item_func_json_array18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17append_json_valueP6StringP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17append_json_valueP6StringP4ItemS0_
func F__ZL17append_json_valueP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL13append_simpleP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13append_simpleP6StringPKcm
func F__ZL13append_simpleP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Item_func_json_insertD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Item_func_json_insertD2Ev
func F__ZN21Item_func_json_insertD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN30Item_func_json_array_intersectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Item_func_json_array_intersectD2Ev
func F__ZN30Item_func_json_array_intersectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z16json_assign_typePjP16st_json_engine_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16json_assign_typePjP16st_json_engine_t
func F__Z16json_assign_typePjP16st_json_engine_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array
func F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z10key_unpackP6StringP5TABLEP6st_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z10key_unpackP6StringP5TABLEP6st_key
func F__Z10key_unpackP6StringP5TABLEP6st_key(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_key_rec_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_key_rec_cmp
func F_key_rec_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j
func F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23mariadb_error_read_onlyv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23mariadb_error_read_onlyv
func F__Z23mariadb_error_read_onlyv(m *base.Module)

//go:linkname F__Z17mysql_lock_tablesP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17mysql_lock_tablesP3THDPP5TABLEjj
func F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13get_lock_dataP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13get_lock_dataP3THDPP5TABLEjj
func F__Z13get_lock_dataP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD
func F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm
func F__ZN6LOGGER17general_log_writeEP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN15Query_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Query_log_eventD2Ev
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb
func F__ZL18binlog_flush_cacheP3THDP17binlog_cache_mngrP9Log_eventbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb
func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD
func F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG6rotateEbPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG6rotateEbPbb
func F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21normalize_binlog_namePcPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21normalize_binlog_namePcPKcb
func F__Z21normalize_binlog_namePcPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD27binlog_start_trans_and_stmtEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD27binlog_start_trans_and_stmtEv
func F__ZN3THD27binlog_start_trans_and_stmtEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD26binlog_write_annotated_rowEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD26binlog_write_annotated_rowEb
func F__ZN3THD26binlog_write_annotated_rowEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG15write_table_mapEP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG15write_table_mapEP3THDP5TABLE
func F__ZN13MYSQL_BIN_LOG15write_table_mapEP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data
func F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory
func F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32

//go:linkname F_compressBound github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compressBound
func F_compressBound(m *base.Module, l0 int32) int32

//go:linkname F__Z19binlog_buf_compressPKhPhjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19binlog_buf_compressPKhPhjPj
func F__Z19binlog_buf_compressPKhPhjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Log_event10write_dataEP16Log_event_writerPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Log_event10write_dataEP16Log_event_writerPKcm
func F__ZN9Log_event10write_dataEP16Log_event_writerPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN26Query_compressed_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN26Query_compressed_log_eventD2Ev
func F__ZN26Query_compressed_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode
func F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN10my_decimalC2EP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10my_decimalC2EP5Field
func F__ZN10my_decimalC2EP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_read_packet_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_net_read_packet_reallen
func F_my_net_read_packet_reallen(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22sel_arg_range_seq_nextPvP18st_key_multi_range github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22sel_arg_range_seq_nextPvP18st_key_multi_range
func F__Z22sel_arg_range_seq_nextPvP18st_key_multi_range(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM
func F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7SEL_ARG19increment_use_countEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG19increment_use_countEl
func F__ZN7SEL_ARG19increment_use_countEl(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG
func F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE
func F__ZL22sel_trees_must_be_oredP15RANGE_OPT_PARAMP8SEL_TREES2_6BitmapILj64EE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_
func F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10SQL_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECTD2Ev
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Json_writer_object3addEPKcy
func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN17Json_writer_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_writer_arrayD2Ev
func F__ZN17Json_writer_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL19print_keyparts_nameP6StringPK16st_key_part_infojj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL19print_keyparts_nameP6StringPK16st_key_part_infojj
func F__ZL19print_keyparts_nameP6StringPK16st_key_part_infojj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info
func F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__Z22store_key_image_to_recP5FieldPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22store_key_image_to_recP5FieldPhj
func F__Z22store_key_image_to_recP5FieldPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM
func F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG6insertEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7SEL_ARG6insertEPS_
func F__ZN7SEL_ARG6insertEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG11tree_deleteEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7SEL_ARG11tree_deleteEPS_
func F__ZN7SEL_ARG11tree_deleteEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique
func F__Z25read_keys_and_merge_scansP3THDP5TABLE4ListI18QUICK_RANGE_SELECTEPS4_P11READ_RECORDbP6BitmapILj64EEPP6Unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL28sel_arg_and_weight_heuristicP15RANGE_OPT_PARAMP7SEL_ARGS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL28sel_arg_and_weight_heuristicP15RANGE_OPT_PARAMP7SEL_ARGS2_
func F__ZL28sel_arg_and_weight_heuristicP15RANGE_OPT_PARAMP7SEL_ARGS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7SEL_ARG9free_treeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7SEL_ARG9free_treeEv
func F__ZN7SEL_ARG9free_treeEv(m *base.Module, l0 int32)

//go:linkname F__ZL9get_rangePP7SEL_ARGS1_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9get_rangePP7SEL_ARGS1_S0_
func F__ZL9get_rangePP7SEL_ARGS1_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field
func F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL15rr_handle_errorP11READ_RECORDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15rr_handle_errorP11READ_RECORDi
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__Z20throw_bounds_warningP3THDPKcbbx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20throw_bounds_warningP3THDPKcbbx
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcbd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20throw_bounds_warningP3THDPKcbd
func F__Z20throw_bounds_warningP3THDPKcbd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item
func F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String
func F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_
func F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE
func F__ZN27Stored_routine_creation_ctx12load_from_dbEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15start_new_transD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15start_new_transD2Ev
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN12Item_splocal20append_value_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_splocal20append_value_for_logEP3THDP6String
func F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root
func F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type
func F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head14set_body_startEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head14set_body_startEP3THDPKc
func F__ZN7sp_head14set_body_startEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head16execute_functionEP3THDPP4ItemjP5FieldPP11sp_rcontextP11Query_arena github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7sp_head16execute_functionEP3THDPP4ItemjP5FieldPP11sp_rcontextP11Query_arena
func F__ZN7sp_head16execute_functionEP3THDPP4ItemjP5FieldPP11sp_rcontextP11Query_arena(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label
func F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9backpatchEP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head9backpatchEP8sp_label
func F__ZN7sp_head9backpatchEP8sp_label(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta
func F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN11sp_pcontext11pop_contextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext11pop_contextEv
func F__ZN11sp_pcontext11pop_contextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E
func F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb
func F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb
func F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj
func F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref
func F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontextD2Ev
func F__ZN11sp_rcontextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item
func F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item
func F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb
func F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL25server_mpvio_write_packetP13st_plugin_vioPKhi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL25server_mpvio_write_packetP13st_plugin_vioPKhi
func F__ZL25server_mpvio_write_packetP13st_plugin_vioPKhi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z12unique_tableP3THDP10TABLE_LISTS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12unique_tableP3THDP10TABLE_LISTS2_j
func F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_
func F__Z29update_non_unique_table_errorP10TABLE_LISTPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Locked_tables_list5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list5resetEv
func F__ZN18Locked_tables_list5resetEv(m *base.Module, l0 int32)

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej
func F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt
func F__Z19find_field_in_tableP3THDP5TABLERK16Lex_ident_columnbPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb
func F__Z20find_field_in_tablesP3THDP10Item_identP10TABLE_LISTS4_P4ListIS3_EPP4Item27find_item_error_report_typebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z22setup_returning_fieldsP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22setup_returning_fieldsP3THDP10TABLE_LIST
func F__Z22setup_returning_fieldsP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb
func F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E
func F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL30vers_update_or_validate_fieldsP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL30vers_update_or_validate_fieldsP5TABLE
func F__ZL30vers_update_or_validate_fieldsP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE
func F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28dynamic_column_error_message23enum_dyncol_func_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dynamic_column_error_message23enum_dyncol_func_result
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE12hlindex_openEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE12hlindex_openEj
func F__ZN5TABLE12hlindex_openEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE12hlindex_lockEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE12hlindex_lockEj
func F__ZN5TABLE12hlindex_lockEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE16unlock_hlindexesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE16unlock_hlindexesEv
func F__ZN5TABLE16unlock_hlindexesEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache16invalidate_tableEP3THDPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache16invalidate_tableEP3THDPhm
func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb
func F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14Item_subselect5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_subselect5printEP6String15enum_query_type
func F__ZN14Item_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_subselectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Item_subselectD2Ev
func F__ZN14Item_subselectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result
func F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh
func F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK13Key_part_spec25check_key_length_for_blobEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK13Key_part_spec25check_key_length_for_blobEv
func F__ZNK13Key_part_spec25check_key_length_for_blobEv(m *base.Module, l0 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD14awake_no_mutexE12killed_stateiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD14awake_no_mutexE12killed_stateiPKc
func F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm
func F__ZN9StatementC2EP3LEXP11st_mem_rootN11Query_arena10enum_stateEm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3THD4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD4initEv
func F__ZN3THD4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN15sp_cursor_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15sp_cursor_arrayD2Ev
func F__ZN15sp_cursor_arrayD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_strmake
func F_thd_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD14update_charsetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD14update_charsetEv
func F__ZN3THD14update_charsetEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THDD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THDD2Ev
func F__ZN3THDD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena10free_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_arena10free_itemsEv
func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD17add_changed_tableEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD17add_changed_tableEPKcm
func F__ZN3THD17add_changed_tableEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD19send_explain_fieldsEP13select_resulthb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD19send_explain_fieldsEP13select_resulthb
func F__ZN3THD19send_explain_fieldsEP13select_resulthb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext
func F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12get_variableERK16sp_rcontext_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD12get_variableERK16sp_rcontext_addr
func F__ZN3THD12get_variableERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9reset_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9reset_thdP3THD
func F__Z9reset_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__Z24thd_get_query_start_dataP3THDPc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24thd_get_query_start_dataP3THDPc
func F__Z24thd_get_query_start_dataP3THDPc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_thd_wait_end
func F_thd_wait_end(m *base.Module, l0 int32)

//go:linkname F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej
func F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state
func F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD41commit_whole_transaction_and_close_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD41commit_whole_transaction_and_close_tablesEv
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15start_new_transC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15start_new_transC2EP3THD
func F__ZN15start_new_transC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev
func F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image
func F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21issue_unsafe_warningsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21issue_unsafe_warningsEv
func F__ZN3THD21issue_unsafe_warningsEv(m *base.Module, l0 int32)

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st
func F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb
func F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler19ha_index_or_rnd_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler19ha_index_or_rnd_endEv
func F__ZN7handler19ha_index_or_rnd_endEv(m *base.Module, l0 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Diagnostics_areaC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Diagnostics_areaC2Eybb
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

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

//go:linkname F__ZL20mysql_ha_close_tableP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20mysql_ha_close_tableP11SQL_HANDLER
func F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m *base.Module, l0 int32)

//go:linkname F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy
func F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy
func F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates
func F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string
func F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t
func F__ZN15Grant_privilege15set_object_nameEP3THDRK17Grant_object_nameP13st_select_lex11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN3LEX11parse_errorEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX11parse_errorEj
func F__ZN3LEX11parse_errorEj(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX16main_select_pushEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16main_select_pushEb
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEXC2Ev
func F__ZN3LEXC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z26sp_create_assignment_instrP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26sp_create_assignment_instrP3THDbb
func F__Z26sp_create_assignment_instrP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit14set_nest_levelEi
func F__ZN18st_select_lex_unit14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN15LEX_MASTER_INFO5resetEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15LEX_MASTER_INFO5resetEb
func F__ZN15LEX_MASTER_INFO5resetEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z7lex_endP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z7lex_endP3LEX
func F__Z7lex_endP3LEX(m *base.Module, l0 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_wc_mb_utf8mb3_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_wc_mb_utf8mb3_escape
func F_my_wc_mb_utf8mb3_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex10test_limitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex10test_limitEv
func F__ZN13st_select_lex10test_limitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit5printEP6String15enum_query_type
func F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list
func F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex23fix_prepare_informationEP3THDPP4ItemS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex23fix_prepare_informationEP3THDPP4ItemS4_
func F__ZN13st_select_lex23fix_prepare_informationEP3THDPP4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex18set_unique_excludeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex18set_unique_excludeEv
func F__ZN13st_select_lex18set_unique_excludeEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX25restore_set_statement_varEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25restore_set_statement_varEv
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX10alloc_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX10alloc_unitEv
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_
func F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN3LEX21stmt_prepare_validateEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX21stmt_prepare_validateEPKc
func F__ZN3LEX21stmt_prepare_validateEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb
func F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item
func F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX20call_statement_startEP3THDP7sp_name
func F__ZN3LEX20call_statement_startEP3THDP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE
func F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD
func F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE
func F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options
func F__ZN3LEX21add_table_foreign_keyEPK25st_mysql_const_lex_stringS2_P11Table_ident11DDL_options(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEC2EPS1_
func F__ZN16Parser_templates3OR7I21Optimizer_hint_parserNS1_16Index_level_hintENS1_16Table_level_hintENS1_12Qb_name_hintENS1_23Max_execution_time_hintENS1_13Semijoin_hintENS1_13Subquery_hintENS1_15Join_order_hintEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13get_key_cachePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13get_key_cachePK25st_mysql_const_lex_string
func F__Z13get_key_cachePK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN9base_list4copyEPKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9base_list4copyEPKS_P11st_mem_root
func F__ZN9base_list4copyEPKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17my_locale_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17my_locale_by_nameRK25st_mysql_const_lex_string
func F__Z17my_locale_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_
func F__Z22memorize_variant_topicP3THDP5TABLEiP13st_find_fieldP4ListI6StringEPS6_S9_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb
func F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b
func F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__Z16dispatch_command19enum_server_commandP3THDPcjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16dispatch_command19enum_server_commandP3THDPcjb
func F__Z16dispatch_command19enum_server_commandP3THDPcjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD
func F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb
func F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11add_join_onP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11add_join_onP3THDP10TABLE_LISTP4Item
func F__Z11add_join_onP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16get_part_for_bufPKhS0_P14partition_infoPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16get_part_for_bufPKhS0_P14partition_infoPj
func F__Z16get_part_for_bufPKhS0_P14partition_infoPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25generate_partition_syntaxP3THDP14partition_infoPjbP14HA_CREATE_INFOP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25generate_partition_syntaxP3THDP14partition_infoPjbP14HA_CREATE_INFOP10Alter_info
func F__Z25generate_partition_syntaxP3THDP14partition_infoPjbP14HA_CREATE_INFOP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z15part_type_errorP3THDP14partition_infoPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15part_type_errorP3THDP14partition_infoPKcS2_
func F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_
func F__ZL26copy_to_part_field_buffersPP5FieldPPhS3_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range
func F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_
func F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST
func F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum
func F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_do_rotate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_rotate
func F_do_rotate(m *base.Module, l0 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL13find_bookmarkPKcS0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL13find_bookmarkPKcS0_i
func F__ZL13find_bookmarkPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12find_sys_varP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12find_sys_varP3THDPKcmbb
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30sync_dynamic_session_variablesP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z30sync_dynamic_session_variablesP3THDb
func F__Z30sync_dynamic_session_variablesP3THDb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Prepared_statementC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Prepared_statementC2EP3THD
func F__ZN18Prepared_statementC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Prepared_statement7prepareEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Prepared_statement7prepareEPKcj
func F__ZN18Prepared_statement7prepareEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9StatementC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9StatementC2Ev
func F__ZN9StatementC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_
func F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN18Prepared_statementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statementD2Ev
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN10field_infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10field_infoD2Ev
func F__ZN10field_infoD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E
func F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z28infer_derived_key_statisticsP18st_select_lex_unitP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28infer_derived_key_statisticsP18st_select_lex_unitP6st_keyj
func F__Z28infer_derived_key_statisticsP18st_select_lex_unitP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4JOIN6reinitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN6reinitEv
func F__ZN4JOIN6reinitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit
func F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb
func F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST
func F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb
func F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item
func F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_
func F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18only_eq_ref_tablesP4JOINP8st_ordery github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18only_eq_ref_tablesP4JOINP8st_ordery
func F__ZL18only_eq_ref_tablesP4JOINP8st_ordery(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj
func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__ZN15Item_bool_func226add_key_fields_optimize_opEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAMb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_bool_func226add_key_fields_optimize_opEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAMb
func F__ZN15Item_bool_func226add_key_fields_optimize_opEP4JOINPP9KEY_FIELDPjyPP14SARGABLE_PARAMb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32)

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref
func F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20join_read_always_keyP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL20join_read_always_keyP13st_join_table
func F__ZL20join_read_always_keyP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__Z20free_underlaid_joinsP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20free_underlaid_joinsP3THDP13st_select_lex
func F__Z20free_underlaid_joinsP3THDP13st_select_lex(m *base.Module, l0 int32)

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values
func F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Item_empty_stringC2EP3THDPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Item_empty_stringC2EP3THDPKcjPK15charset_info_st
func F__ZN17Item_empty_stringC2EP3THDPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18view_store_optionsP3THDP10TABLE_LISTP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18view_store_optionsP3THDP10TABLE_LISTP6String
func F__Z18view_store_optionsP3THDP10TABLE_LISTP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17add_table_optionsP3THDP5TABLEP22Table_specification_stbbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL17add_table_optionsP3THDP5TABLEP22Table_specification_stbbP6String
func F__ZL17add_table_optionsP3THDP5TABLEP22Table_specification_stbbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option
func F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL23get_field_default_valueP3THDP5FieldP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23get_field_default_valueP3THDP5FieldP6Stringb
func F__ZL23get_field_default_valueP3THDP5FieldP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_
func F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc
func F__Z19store_schema_paramsP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17store_schema_procP3THDP5TABLES2_P22st_lookup_field_valuesbPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17store_schema_procP3THDP5TABLES2_P22st_lookup_field_valuesbPKc
func F__Z17store_schema_procP3THDP5TABLES2_P22st_lookup_field_valuesbPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL28store_key_cache_table_recordP3THDP5TABLEPKcmP12st_key_cachejj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL28store_key_cache_table_recordP3THDP5TABLEPKcmP12st_key_cachejj
func F__ZL28store_key_cache_table_recordP3THDP5TABLEPKcmP12st_key_cachejj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST
func F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14is_eits_usableP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14is_eits_usableP5Field
func F__Z14is_eits_usableP5Field(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN13Binary_string4copyERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Binary_string4copyERKS_
func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string4copyEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Binary_string4copyEPKcm
func F__ZN13Binary_string4copyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj
func F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string15append_longlongEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string15append_longlongEx
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String20append_parenthesizedEli github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String20append_parenthesizedEli
func F__ZN6String20append_parenthesizedEli(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string7replaceEjjPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string7replaceEjjPKcj
func F__ZN13Binary_string7replaceEjjPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__Z19copy_if_not_allocedP6StringS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19copy_if_not_allocedP6StringS0_m
func F__Z19copy_if_not_allocedP6StringS0_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String23append_for_single_quoteEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String23append_for_single_quoteEPKcm
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st
func F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN6String15append_semi_hexEPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6String15append_semi_hexEPKcjPK15charset_info_st
func F__ZN6String15append_semi_hexEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21filename_to_tablenamePKcPcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21filename_to_tablenamePKcPcmb
func F__Z21filename_to_tablenamePKcPcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc
func F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb
func F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i
func F__ZL35mysql_prepare_create_table_finalizeP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx
func F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob
func F__Z20mysql_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry
func F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32)

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry
func F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_
func F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAM5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20TRIGGER_RENAME_PARAM5resetEv
func F__ZN20TRIGGER_RENAME_PARAM5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty
func F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN13st_select_lex7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex7cleanupEv
func F__ZN13st_select_lex7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__Z17check_key_in_viewP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17check_key_in_viewP3THDP10TABLE_LIST
func F__Z17check_key_in_viewP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_function17reserve_op_bufferEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Gcalc_function17reserve_op_bufferEj
func F__ZN14Gcalc_function17reserve_op_bufferEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_function12alloc_statesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Gcalc_function12alloc_statesEv
func F__ZN14Gcalc_function12alloc_statesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_function14count_internalEPKcjPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Gcalc_function14count_internalEPKcjPS1_
func F__ZN14Gcalc_function14count_internalEPKcjPS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN27Gcalc_operation_transporter9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN27Gcalc_operation_transporter9add_pointEdd
func F__ZN27Gcalc_operation_transporter9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE
func F__ZN21Gcalc_result_receiver11start_shapeEN14Gcalc_function10shape_typeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_list13alloc_new_blkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14Gcalc_dyn_list13alloc_new_blkEv
func F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listD2Ev
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15gcalc_sub_coordPjiPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15gcalc_sub_coordPjiPKjS1_
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16gcalc_mul_coord1PjPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16gcalc_mul_coord1PjPKjS1_
func F__Z16gcalc_mul_coord1PjPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN23Gcalc_shape_transporter13int_add_pointEjdd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Gcalc_shape_transporter13int_add_pointEjdd
func F__ZN23Gcalc_shape_transporter13int_add_pointEjdd(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32

//go:linkname F__ZN19Gcalc_scan_iterator5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Gcalc_scan_iterator5resetEv
func F__ZN19Gcalc_scan_iterator5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator4stepEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Gcalc_scan_iterator4stepEv
func F__ZN19Gcalc_scan_iterator4stepEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj
func F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table
func F__Z18get_table_categoryRK12Lex_ident_dbRK15Lex_ident_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z14open_table_defP3THDP11TABLE_SHAREj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14open_table_defP3THDP11TABLE_SHAREj
func F__Z14open_table_defP3THDP11TABLE_SHAREj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh
func F__ZN28Column_definition_attributes18frm_unpack_charsetEP11TABLE_SHAREPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE25check_sequence_privilegesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE25check_sequence_privilegesEP3THD
func F__ZN5TABLE25check_sequence_privilegesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE
func F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z16append_unescapedP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16append_unescapedP6StringPKcmb
func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z9get_fieldP11st_mem_rootP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9get_fieldP11st_mem_rootP5Field
func F__Z9get_fieldP11st_mem_rootP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z17check_column_nameRK11Lex_cstring github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17check_column_nameRK11Lex_cstring
func F__Z17check_column_nameRK11Lex_cstring(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def
func F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST8get_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST8get_unitEv
func F__ZN10TABLE_LIST8get_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL14merge_on_condsP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14merge_on_condsP3THDP10TABLE_LISTb
func F__ZL14merge_on_condsP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE18verify_constraintsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE18verify_constraintsEb
func F__ZN5TABLE18verify_constraintsEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root
func F__ZN10TABLE_LIST17set_insert_valuesEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Natural_join_column11create_itemEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Natural_join_column11create_itemEP3THD
func F__ZN19Natural_join_column11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Field_iterator_view11create_itemEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Field_iterator_view11create_itemEP3THD
func F__ZN19Field_iterator_view11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE18mark_index_columnsEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE18mark_index_columnsEjP9st_bitmap
func F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE21update_default_fieldsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE21update_default_fieldsEb
func F__ZN5TABLE21update_default_fieldsEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD
func F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b
func F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST14handle_derivedEP3LEXj
func F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST13is_with_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_with_tableEv
func F__ZN10TABLE_LIST13is_with_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8TR_tableC2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableC2EP3THDb
func F__ZN8TR_tableC2EP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8TR_table5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8TR_table5checkEb
func F__ZN8TR_table5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8TR_tableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableD2Ev
func F__ZN8TR_tableD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN8TR_table6updateEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8TR_table6updateEyy
func F__ZN8TR_table6updateEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F__ZN8TR_table5queryEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8TR_table5queryEy
func F__ZN8TR_table5queryEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t
func F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32)

//go:linkname F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t
func F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN6Unique12get_use_costEP3THDPjmjmdbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6Unique12get_use_costEP3THDPjmjmdbPb
func F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) float64

//go:linkname F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler
func F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN14partition_info19add_named_partitionEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info19add_named_partitionEPKcm
func F__ZN14partition_info19add_named_partitionEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj
func F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_
func F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23thd_init_client_charsetP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23thd_init_client_charsetP3THDj
func F__Z23thd_init_client_charsetP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL13check_charsetP7sys_varP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13check_charsetP7sys_varP3THDP7set_var
func F__ZL13check_charsetP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26is_set_timestamp_forbiddenP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26is_set_timestamp_forbiddenP3THD
func F__Z26is_set_timestamp_forbiddenP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z24default_regex_flags_pcreP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24default_regex_flags_pcreP3THD
func F__Z24default_regex_flags_pcreP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb
func F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11FVectorNode16load_from_recordEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11FVectorNode16load_from_recordEP5TABLE
func F__ZN11FVectorNode16load_from_recordEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16mhnsw_invalidateP5TABLEPKhP6st_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16mhnsw_invalidateP5TABLEPKhP6st_key
func F__Z16mhnsw_invalidateP5TABLEPKhP6st_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IbEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IbEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IbEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z18ut_print_timestampP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ut_print_timestampP8_IO_FILE
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32)

//go:linkname F__Z12ut_print_bufP8_IO_FILEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12ut_print_bufP8_IO_FILEPKvm
func F__Z12ut_print_bufP8_IO_FILEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm
func F__Z16ut_print_buf_hexRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm
func F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc
func F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9ut_strerr7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9ut_strerr7dberr_t
func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsE7dberr_t
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib4infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN2ib4infoD2Ev
func F__ZN2ib4infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib4warnD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib4warnD2Ev
func F__ZN2ib4warnD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib5errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib5errorD2Ev
func F__ZN2ib5errorD2Ev(m *base.Module, l0 int32)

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

//go:linkname F__Z10rbt_insertP8ib_rbt_tPKvS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_insertP8ib_rbt_tPKvS2_
func F__Z10rbt_insertP8ib_rbt_tPKvS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t
func F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E
func F__Z14rbt_search_cmpPK8ib_rbt_tP14ib_rbt_bound_tPKvPFiS5_S5_EPFiS5_S5_S5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_tpool_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_tpool_wait_begin
func F_tpool_wait_begin(m *base.Module)

//go:linkname F_tpool_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_tpool_wait_end
func F_tpool_wait_end(m *base.Module)

//go:linkname F__ZN5tpool10task_group13set_max_tasksEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5tpool10task_group13set_max_tasksEj
func F__ZN5tpool10task_group13set_max_tasksEj(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__Z19buf_calc_page_crc32PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19buf_calc_page_crc32PKh
func F__Z19buf_calc_page_crc32PKh(m *base.Module, l0 int32) int32

//go:linkname F__Z14ut_fold_binaryPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14ut_fold_binaryPKhm
func F__Z14ut_fold_binaryPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8DatafileC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8DatafileC2ERKS_
func F__ZN8DatafileC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z13flst_validatePK11buf_block_ttP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13flst_validatePK11buf_block_ttP5mtr_t
func F__Z13flst_validatePK11buf_block_ttP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z9eval_funcP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9eval_funcP11func_node_t
func F__Z9eval_funcP11func_node_t(m *base.Module, l0 int32)

//go:linkname F__Z12dtuple_printP8_IO_FILEPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12dtuple_printP8_IO_FILEPK8dtuple_t
func F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t
func F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t
func F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31trx_undo_mem_create_at_db_startP10trx_rseg_tmj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z31trx_undo_mem_create_at_db_startP10trx_rseg_tmj
func F__Z31trx_undo_mem_create_at_db_startP10trx_rseg_tmj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15trx_undo_assignP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15trx_undo_assignP5mtr_tP7dberr_t
func F__Z15trx_undo_assignP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t
func F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t
func F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t
func F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z15log_decrypt_mtrPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15log_decrypt_mtrPhPKh
func F__Z15log_decrypt_mtrPhPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t
func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17fil_page_compressPKhPhjmb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17fil_page_compressPKhPhjmb
func F__Z17fil_page_compressPKhPhjmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19fil_page_decompressPhS_j github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19fil_page_decompressPhS_j
func F__Z19fil_page_decompressPhS_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc
func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10IndexPurge15garbage_collectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10IndexPurge15garbage_collectEv
func F__ZN10IndexPurge15garbage_collectEv(m *base.Module, l0 int32) int32

//go:linkname F__Z32row_import_update_discarded_flagP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z32row_import_update_discarded_flagP5trx_tyb
func F__Z32row_import_update_discarded_flagP5trx_tyb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZL18row_import_cleanupP14row_prebuilt_t7dberr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL18row_import_cleanupP14row_prebuilt_t7dberr_tP12dict_table_t
func F__ZL18row_import_cleanupP14row_prebuilt_t7dberr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import
func F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23handle_instant_metadataP12dict_table_tRK10row_import github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL23handle_instant_metadataP12dict_table_tRK10row_import
func F__ZL23handle_instant_metadataP12dict_table_tRK10row_import(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_
func F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13PageConverterD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13PageConverterD2Ev
func F__ZN13PageConverterD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN10IndexPurgeC2EP5trx_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10IndexPurgeC2EP5trx_tP12dict_index_t
func F__ZN10IndexPurgeC2EP5trx_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t21drop_table_statisticsERK12table_name_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t21drop_table_statisticsERK12table_name_t
func F__ZN5trx_t21drop_table_statisticsERK12table_name_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t10drop_tableERK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t10drop_tableERK12dict_table_t
func F__ZN5trx_t10drop_tableERK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE
func F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28row_mysql_store_true_var_lenPhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28row_mysql_store_true_var_lenPhmm
func F__Z28row_mysql_store_true_var_lenPhmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17row_mysql_pad_colmPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17row_mysql_pad_colmPhm
func F__Z17row_mysql_pad_colmPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17row_prebuilt_freeP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17row_prebuilt_freeP14row_prebuilt_t
func F__Z17row_prebuilt_freeP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t
func F__ZL27row_get_prebuilt_insert_rowP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z14row_lock_tableP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14row_lock_tableP14row_prebuilt_t
func F__Z14row_lock_tableP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t
func F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25row_mysql_delay_if_neededv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25row_mysql_delay_if_neededv
func F__ZL25row_mysql_delay_if_neededv(m *base.Module)

//go:linkname F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t
func F__Z32row_create_update_node_for_mysqlP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk
func F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi
func F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t
func F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t
func F__ZL16rtr_page_cal_mbrPK12dict_index_tPK11buf_block_tP7rtr_mbrP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t
func F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t
func F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25row_ins_foreign_trx_printP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25row_ins_foreign_trx_printP5trx_t
func F__ZL25row_ins_foreign_trx_printP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZL26row_ins_foreign_report_errPKcP9que_thr_tP14dict_foreign_tPKhPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL26row_ins_foreign_report_errPKcP9que_thr_tP14dict_foreign_tPKhPK8dtuple_t
func F__ZL26row_ins_foreign_report_errPKcP9que_thr_tP14dict_foreign_tPKhPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL28row_ins_foreign_fill_virtualP10upd_node_tPKhP12dict_index_tS0_P14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL28row_ins_foreign_fill_virtualP10upd_node_tPKhP12dict_index_tS0_P14dict_foreign_t
func F__ZL28row_ins_foreign_fill_virtualP10upd_node_tPKhP12dict_index_tS0_P14dict_foreign_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20mem_heap_create_funcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20mem_heap_create_funcmm
func F__ZL20mem_heap_create_funcmm(m *base.Module, l0 int32) int32

//go:linkname F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t
func F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32

//go:linkname F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm
func F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t
func F__ZL33row_ins_check_foreign_constraintsP12dict_table_tP12dict_index_tbP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t
func F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t
func F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t
func F__Z21fts_index_fetch_nodesP5trx_tPP10que_fork_tP11fts_table_tPK12fts_string_tP11fts_fetch_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22fts_optimize_add_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22fts_optimize_add_tableP12dict_table_t
func F__Z22fts_optimize_add_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z19fts_sync_during_ddlP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19fts_sync_during_ddlP12dict_table_t
func F__Z19fts_sync_during_ddlP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z14fts_cache_initP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_cache_initP11fts_cache_t
func F__Z14fts_cache_initP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__Z28fts_cache_index_cache_createP12dict_table_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28fts_cache_index_cache_createP12dict_table_tP12dict_index_t
func F__Z28fts_cache_index_cache_createP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t
func F__Z14fts_drop_indexP12dict_table_tP12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t
func F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21fts_lock_index_tablesP5trx_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fts_lock_index_tablesP5trx_tRK12dict_index_t
func F__Z21fts_lock_index_tablesP5trx_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14fts_lock_tableP5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14fts_lock_tableP5trx_tPKc
func F__ZL14fts_lock_tableP5trx_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22fts_lock_common_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22fts_lock_common_tablesP5trx_tRK12dict_table_t
func F__Z22fts_lock_common_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb
func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fts_drop_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15fts_drop_tablesP5trx_tRK12dict_table_t
func F__Z15fts_drop_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14fts_trx_createP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14fts_trx_createP5trx_t
func F__Z14fts_trx_createP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state
func F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z19fts_get_next_doc_idPK12dict_table_tPy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19fts_get_next_doc_idPK12dict_table_tPy
func F__Z19fts_get_next_doc_idPK12dict_table_tPy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14fts_init_indexP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14fts_init_indexP12dict_table_tb
func F__Z14fts_init_indexP12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb
func F__Z17fts_load_stopwordPK12dict_table_tP5trx_tPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t
func F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm
func F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL8fts_syncP10fts_sync_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8fts_syncP10fts_sync_tbb
func F__ZL8fts_syncP10fts_sync_tbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24fts_valid_stopword_tablePKcPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24fts_valid_stopword_tablePKcPS0_
func F__Z24fts_valid_stopword_tablePKcPS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st
func F__Z15fts_check_tokenPK12fts_string_tPK8ib_rbt_tPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18fts_get_token_sizePK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18fts_get_token_sizePK15charset_info_stPKcm
func F__Z18fts_get_token_sizePK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t
func F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t
func F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy
func F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ZN5fts_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5fts_tD2Ev
func F__ZN5fts_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z10fts_createP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10fts_createP12dict_table_t
func F__Z10fts_createP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt
func F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt
func F__ZN8PageBulk10insertPageILNS_6formatE0EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7BtrBulk6insertEP8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6insertEP8dtuple_tm
func F__ZN7BtrBulk6insertEP8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZN7BtrBulk6finishE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6finishE7dberr_t
func F__ZN7BtrBulk6finishE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm
func F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t
func F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m
func F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t
func F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 float64, l8 int32) int32

//go:linkname F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_
func F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL26row_merge_file_create_modePKci github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26row_merge_file_create_modePKci
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32

//go:linkname F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t
func F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 float64, l9 float64, l10 int32, l11 int32) int32

//go:linkname F__ZN16row_merge_bulk_t17write_to_tmp_fileEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16row_merge_bulk_t17write_to_tmp_fileEm
func F__ZN16row_merge_bulk_t17write_to_tmp_fileEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t
func F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5trx_t21bulk_insert_apply_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5trx_t21bulk_insert_apply_lowEv
func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN20trx_mod_table_time_t17start_bulk_insertEP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20trx_mod_table_time_t17start_bulk_insertEP12dict_table_tb
func F__ZN20trx_mod_table_time_t17start_bulk_insertEP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL31trx_undo_page_report_modify_extPhS_mmPPKhPm16spatial_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31trx_undo_page_report_modify_extPhS_mmPPKhPm16spatial_status_t
func F__ZL31trx_undo_page_report_modify_extPhS_mmPPKhPm16spatial_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t
func F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t
func F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t
func F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL13row_build_lowmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPK16dict_add_v_col_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL13row_build_lowmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPK16dict_add_v_col_tPKmPP9row_ext_tP16mem_block_info_t
func F__ZL13row_build_lowmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPK16dict_add_v_col_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t
func F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15upd_node_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15upd_node_createP16mem_block_info_t
func F__Z15upd_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z12row_upd_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12row_upd_stepP9que_thr_t
func F__Z12row_upd_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10upd_node_t16vers_make_deleteEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10upd_node_t16vers_make_deleteEP5trx_t
func F__ZN10upd_node_t16vers_make_deleteEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8pars_sqlP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z8pars_sqlP11pars_info_tPKc
func F__Z8pars_sqlP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26pars_info_add_int4_literalP11pars_info_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26pars_info_add_int4_literalP11pars_info_tPKcm
func F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj
func F__Z27pars_info_bind_int4_literalP11pars_info_tPKcPKj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy
func F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25pars_info_add_ull_literalP11pars_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25pars_info_add_ull_literalP11pars_info_tPKcy
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z26pars_info_bind_ull_literalP11pars_info_tPKcPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26pars_info_bind_ull_literalP11pars_info_tPKcPKy
func F__Z26pars_info_bind_ull_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z35dict_stats_persistent_storage_checkb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z35dict_stats_persistent_storage_checkb
func F__Z35dict_stats_persistent_storage_checkb(m *base.Module) int32

//go:linkname F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm
func F__ZL23dict_table_schema_checkPKN12_GLOBAL__N_111TableSchemaEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t
func F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj
func F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL15dict_stats_saveP12dict_table_tjy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15dict_stats_saveP12dict_table_tjy
func F__ZL15dict_stats_saveP12dict_table_tjy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t
func F__Z32dict_stats_update_persistent_tryP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t
func F__Z34dict_stats_delete_from_table_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t
func F__Z34dict_stats_delete_from_index_statsPKcS0_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15my_error_innodb7dberr_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15my_error_innodb7dberr_tPKcm
func F__Z15my_error_innodb7dberr_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL24commit_unlock_and_unlinkP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24commit_unlock_and_unlinkP5trx_t
func F__ZL24commit_unlock_and_unlinkP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN23ha_innobase_inplace_ctx11log_failureEP18Alter_inplace_infoP5TABLE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN23ha_innobase_inplace_ctx11log_failureEP18Alter_inplace_infoP5TABLE7dberr_t
func F__ZN23ha_innobase_inplace_ctx11log_failureEP18Alter_inplace_infoP5TABLE7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22commit_cache_norebuildP18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES5_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22commit_cache_norebuildP18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES5_P5trx_t
func F__Z22commit_cache_norebuildP18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES5_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL32innobase_online_rebuild_log_freeP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL32innobase_online_rebuild_log_freeP12dict_table_t
func F__ZL32innobase_online_rebuild_log_freeP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL27innobase_update_foreign_tryP23ha_innobase_inplace_ctxP5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27innobase_update_foreign_tryP23ha_innobase_inplace_ctxP5trx_tPKc
func F__ZL27innobase_update_foreign_tryP23ha_innobase_inplace_ctxP5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26innobase_rename_column_tryRK23ha_innobase_inplace_ctxP5trx_tPKcS5_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL26innobase_rename_column_tryRK23ha_innobase_inplace_ctxP5trx_tPKcS5_S5_
func F__ZL26innobase_rename_column_tryRK23ha_innobase_inplace_ctxP5trx_tPKcS5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20innobase_instant_tryPK18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES6_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20innobase_instant_tryPK18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES6_P5trx_t
func F__ZL20innobase_instant_tryPK18Alter_inplace_infoP23ha_innobase_inplace_ctxPK5TABLES6_P5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN23ha_innobase_inplace_ctxD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN23ha_innobase_inplace_ctxD2Ev
func F__ZN23ha_innobase_inplace_ctxD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t
func F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12dict_index_t19clear_instant_alterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_index_t19clear_instant_alterEv
func F__ZN12dict_index_t19clear_instant_alterEv(m *base.Module, l0 int32)

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt
func F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm
func F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t
func F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL28page_cur_directory_corruptedRK11buf_block_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28page_cur_directory_corruptedRK11buf_block_tRK12dict_index_t
func F__ZL28page_cur_directory_corruptedRK11buf_block_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm
func F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t
func F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN11ib_vcol_rowD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ib_vcol_rowD2Ev
func F__ZN11ib_vcol_rowD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm
func F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24que_graph_free_recursivePv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24que_graph_free_recursivePv
func F__Z24que_graph_free_recursivePv(m *base.Module, l0 int32)

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z15que_run_threadsP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15que_run_threadsP9que_thr_t
func F__Z15que_run_threadsP9que_thr_t(m *base.Module, l0 int32)

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10trx_rseg_t7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10trx_rseg_t7destroyEv
func F__ZN10trx_rseg_t7destroyEv(m *base.Module, l0 int32)

//go:linkname F__ZN9trx_sys_t15history_exceedsEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9trx_sys_t15history_exceedsEm
func F__ZN9trx_sys_t15history_exceedsEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_
func F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16lock_has_to_waitPK9ib_lock_tS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16lock_has_to_waitPK9ib_lock_tS1_
func F__Z16lock_has_to_waitPK9ib_lock_tS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9lock_waitP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z9lock_waitP9que_thr_t
func F__Z9lock_waitP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t
func F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_
func F__Z24lock_move_rec_list_startPK11buf_block_tS1_PKhS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem
func F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm
func F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19lock_table_childrenP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19lock_table_childrenP12dict_table_tP5trx_t
func F__Z19lock_table_childrenP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm
func F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t
func F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25lock_unlock_table_autoincP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25lock_unlock_table_autoincP5trx_t
func F__Z25lock_unlock_table_autoincP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm
func F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19dict_mem_table_freeP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19dict_mem_table_freeP12dict_table_t
func F__Z19dict_mem_table_freeP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z21dict_mem_index_createP12dict_table_tPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21dict_mem_index_createP12dict_table_tPKcmm
func F__Z21dict_mem_index_createP12dict_table_tPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z35dict_mem_create_temporary_tablenameP16mem_block_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z35dict_mem_create_temporary_tablenameP16mem_block_info_tPKcy
func F__Z35dict_mem_create_temporary_tablenameP16mem_block_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN12dict_table_t19deserialise_columnsEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_table_t19deserialise_columnsEPKhm
func F__ZN12dict_table_t19deserialise_columnsEPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7btr_sea9partition15rollback_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7btr_sea9partition15rollback_insertEv
func F__ZN7btr_sea9partition15rollback_insertEv(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea9partition6insertEjPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7btr_sea9partition6insertEjPKh
func F__ZN7btr_sea9partition6insertEjPKh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj
func F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_
func F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25btr_root_adjust_on_importP5trx_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25btr_root_adjust_on_importP5trx_tPK12dict_index_t
func F__Z25btr_root_adjust_on_importP5trx_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t
func F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb
func F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy
func F__Z30btr_read_autoinc_with_fallbackPK12dict_table_tjmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F__Z17btr_write_autoincP5trx_tP12dict_index_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17btr_write_autoincP5trx_tP12dict_index_tyb
func F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15fsp_header_initP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fsp_header_initP11fil_space_tjP5mtr_t
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t
func F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t
func F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm
func F__ZNSt3__26vectorIP11buf_block_tNS_9allocatorIS2_EEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t
func F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb
func F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_
func F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17fil_space_decryptPK11fil_space_tPhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_space_decryptPK11fil_space_tPhS2_
func F__Z17fil_space_decryptPK11fil_space_tPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_
func F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo11flush_up_toEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11flush_up_toEyj
func F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy
func F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN19binlog_chunk_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19binlog_chunk_readerD2Ev
func F__ZN19binlog_chunk_readerD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19binlog_chunk_reader4seekEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19binlog_chunk_reader4seekEyy
func F__ZN19binlog_chunk_reader4seekEyy(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZN21handler_binlog_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN21handler_binlog_readerD2Ev
func F__ZN21handler_binlog_readerD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t15garbage_collectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10recv_sys_t15garbage_collectEv
func F__ZN10recv_sys_t15garbage_collectEv(m *base.Module)

//go:linkname F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm
func F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10recv_sys_t5applyEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t5applyEb
func F__ZN10recv_sys_t5applyEb(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm
func F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11fil_space_t13set_corruptedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11fil_space_t13set_corruptedEv
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t12try_to_closeEPS_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t12try_to_closeEPS_b
func F__ZN11fil_space_t12try_to_closeEPS_b(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13fil_space_getj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13fil_space_getj
func F__Z13fil_space_getj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t16prepare_acquiredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11fil_space_t16prepare_acquiredEv
func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32

//go:linkname F__Z23fil_assign_new_space_idPj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23fil_assign_new_space_idPj
func F__Z23fil_assign_new_space_idPj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__Z21fil_delete_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fil_delete_tablespacej
func F__Z21fil_delete_tablespacej(m *base.Module, l0 int32) int32

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t
func F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z33fil_space_for_table_exists_in_memjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z33fil_space_for_table_exists_in_memjj
func F__Z33fil_space_for_table_exists_in_memjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t
func F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z32os_file_create_subdirs_if_neededPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z32os_file_create_subdirs_if_neededPKc
func F__Z32os_file_create_subdirs_if_neededPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_set_sizePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16os_file_set_sizePKciyb
func F__Z16os_file_set_sizePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__Z18os_file_get_statusPKcP14os_file_stat_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18os_file_get_statusPKcP14os_file_stat_tbb
func F__Z18os_file_get_statusPKcP14os_file_stat_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm
func F__ZNSt3__26vectorIN5tpool5aiocbENS_9allocatorIS2_EEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__ZN10fil_node_t10read_page0EPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10fil_node_t10read_page0EPKhb
func F__ZN10fil_node_t10read_page0EPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20buf_flush_list_spaceP11fil_space_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_list_spaceP11fil_space_tPm
func F__Z20buf_flush_list_spaceP11fil_space_tPm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15buf_flush_aheadyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15buf_flush_aheadyb
func F__Z15buf_flush_aheadyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__Z20buf_flush_sync_batchyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_sync_batchyb
func F__Z20buf_flush_sync_batchyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9mtr_buf_t4pushIPhEET_j github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9mtr_buf_t4pushIPhEET_j
func F__ZN9mtr_buf_t4pushIPhEET_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z11page_createP11buf_block_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11page_createP11buf_block_tP5mtr_tb
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t
func F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32)

//go:linkname F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t
func F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t6memsetEPK11buf_block_tmmh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t6memsetEPK11buf_block_tmmh
func F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_
func F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb
func F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t
func F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t
func F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t
func F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16mem_heap_strduplP16mem_block_info_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16mem_heap_strduplP16mem_block_info_tPKcm
func F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh
func F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z20dict_tf_to_fsp_flagsj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20dict_tf_to_fsp_flagsj
func F__Z20dict_tf_to_fsp_flagsj(m *base.Module, l0 int32) int32

//go:linkname F__Z17dict_load_indexesP5mtr_tP12dict_table_tbP16mem_block_info_t17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17dict_load_indexesP5mtr_tP12dict_table_tbP16mem_block_info_t17dict_err_ignore_t
func F__Z17dict_load_indexesP5mtr_tP12dict_table_tbP16mem_block_info_t17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t
func F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z31dict_get_and_save_data_dir_pathP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z31dict_get_and_save_data_dir_pathP12dict_table_t
func F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t8get_sizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t8get_sizeEv
func F__ZN11fil_space_t8get_sizeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE
func F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t
func F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z21dict_load_table_on_idy17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21dict_load_table_on_idy17dict_err_ignore_t
func F__Z21dict_load_table_on_idy17dict_err_ignore_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZNK12dict_index_t22contains_col_or_prefixEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12dict_index_t22contains_col_or_prefixEmb
func F__ZNK12dict_index_t22contains_col_or_prefixEmb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_
func F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_
func F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket
func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_stats4openEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10dict_stats4openEP3THD
func F__ZN10dict_stats4openEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10dict_stats5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10dict_stats5closeEv
func F__ZN10dict_stats5closeEv(m *base.Module, l0 int32)

//go:linkname F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t
func F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12dict_table_t12add_to_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12dict_table_t12add_to_cacheEv
func F__ZN12dict_table_t12add_to_cacheEv(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb
func F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t
func F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m *base.Module, l0 int32)

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z12mem_heap_dupP16mem_block_info_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12mem_heap_dupP16mem_block_info_tPKvm
func F__Z12mem_heap_dupP16mem_block_info_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_
func F__Z19row_log_table_applyP9que_thr_tP12dict_table_tP5TABLEP16ut_stage_alter_tS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12row_log_freeP9row_log_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12row_log_freeP9row_log_t
func F__Z12row_log_freeP9row_log_t(m *base.Module, l0 int32)

//go:linkname F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t
func F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format
func F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb
func F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm
func F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format
func F__ZL30rec_init_offsets_comp_ordinaryILb0ELb1EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t
func F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t
func F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t
func F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t
func F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19page_zip_decompressP14page_zip_des_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19page_zip_decompressP14page_zip_des_tPhm
func F__Z19page_zip_decompressP14page_zip_des_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t
func F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN5mtr_t7memmoveERK11buf_block_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7memmoveERK11buf_block_tmmm
func F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t
func F__Z23page_zip_write_blob_ptrP11buf_block_tPKhP12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z22page_zip_rec_set_ownedP11buf_block_tPKhmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22page_zip_rec_set_ownedP11buf_block_tPKhmP5mtr_t
func F__Z22page_zip_rec_set_ownedP11buf_block_tPKhmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb
func F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL15buf_dump_status15status_severityPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15buf_dump_status15status_severityPKcz
func F__ZL15buf_dump_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL22buf_dump_generate_pathPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL22buf_dump_generate_pathPcm
func F__ZL22buf_dump_generate_pathPcm(m *base.Module, l0 int32)

//go:linkname F__ZN15page_hash_latch15write_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15page_hash_latch15write_lock_waitEv
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z21buf_page_is_corruptedbPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21buf_page_is_corruptedbPKhj
func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9range_set9add_rangeE7range_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9range_set9add_rangeE7range_t
func F__ZN9range_set9add_rangeE7range_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t
func F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN11fil_space_t9free_pageILb0EEEvj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11fil_space_t9free_pageILb0EEEvj
func F__ZN11fil_space_t9free_pageILb0EEEvj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj
func F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30buf_page_verify_crypt_checksumPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z30buf_page_verify_crypt_checksumPKhj
func F__Z30buf_page_verify_crypt_checksumPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__ZL20buf_LRU_remove_blockP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20buf_LRU_remove_blockP10buf_page_t
func F__ZL20buf_LRU_remove_blockP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z17buf_LRU_add_blockP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17buf_LRU_add_blockP10buf_page_tb
func F__Z17buf_LRU_add_blockP10buf_page_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_page_tC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_page_tC2ERKS_
func F__ZN10buf_page_tC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15mem_heap_printfP16mem_block_info_tPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mem_heap_printfP16mem_block_info_tPKcz
func F__Z15mem_heap_printfP16mem_block_info_tPKcz(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm
func F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt
func F__ZN15trx_i_s_cache_t3addERK9ib_lock_tt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t
func F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN11purge_sys_t18wake_if_not_activeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11purge_sys_t18wake_if_not_activeEv
func F__ZN11purge_sys_t18wake_if_not_activeEv(m *base.Module)

//go:linkname F__ZN17group_commit_lock7acquireEyPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17group_commit_lock7acquireEyPK19completion_callback
func F__ZN17group_commit_lock7acquireEyPK19completion_callback(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN5log_t10close_fileEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5log_t10close_fileEb
func F__ZN5log_t10close_fileEb(m *base.Module)

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__ZN5log_t13resize_renameEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5log_t13resize_renameEv
func F__ZN5log_t13resize_renameEv(m *base.Module) int32

//go:linkname F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_
func F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24srv_undo_tablespace_openbPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24srv_undo_tablespace_openbPKcj
func F__ZL24srv_undo_tablespace_openbPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15create_log_fileby github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15create_log_fileby
func F__ZL15create_log_fileby(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZL16delete_log_filesv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16delete_log_filesv
func F__ZL16delete_log_filesv(m *base.Module)

//go:linkname F__ZN10dict_sys_t4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t4lockEv
func F__ZN10dict_sys_t4lockEv(m *base.Module)

//go:linkname F__Z26srv_get_meta_data_filenameP12dict_table_tPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26srv_get_meta_data_filenameP12dict_table_tPcm
func F__Z26srv_get_meta_data_filenameP12dict_table_tPcm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm
func F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN9trx_sys_t11register_rwEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9trx_sys_t11register_rwEP5trx_t
func F__ZN9trx_sys_t11register_rwEP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9mtr_buf_t4pushEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9mtr_buf_t4pushEPKhj
func F__ZN9mtr_buf_t4pushEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZL13trx_start_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13trx_start_lowP5trx_tb
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z18trx_get_trx_by_xidPK5xid_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18trx_get_trx_by_xidPK5xid_t
func F__Z18trx_get_trx_by_xidPK5xid_t(m *base.Module, l0 int32) int32

//go:linkname F__Z28trx_start_if_not_started_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28trx_start_if_not_started_lowP5trx_tb
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN10TrxFactory4initEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TrxFactory4initEP5trx_t
func F__ZN10TrxFactory4initEP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb
func F__Z13fts_ast_visit14fts_ast_oper_tP14fts_ast_node_tPF7dberr_tS_S1_PvES3_Pb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL15fts_query_cacheP11fts_query_tPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15fts_query_cacheP11fts_query_tPK12fts_string_t
func F__ZL15fts_query_cacheP11fts_query_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24fts_query_process_doc_idP11fts_query_tyf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24fts_query_process_doc_idP11fts_query_tyf
func F__ZL24fts_query_process_doc_idP11fts_query_tyf(m *base.Module, l0 int32, l1 int64, l2 float32) int32

//go:linkname F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t
func F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm
func F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL15fts_query_unionP11fts_query_tP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15fts_query_unionP11fts_query_tP12fts_string_t
func F__ZL15fts_query_unionP11fts_query_tP12fts_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm
func F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21thd_lock_wait_timeoutP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21thd_lock_wait_timeoutP3THD
func F__Z21thd_lock_wait_timeoutP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z15dtype_get_mblenmmPjS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15dtype_get_mblenmmPjS_
func F__Z15dtype_get_mblenmmPjS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21innobase_next_autoincyyyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21innobase_next_autoincyyyyy
func F__Z21innobase_next_autoincyyyyy(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64

//go:linkname F__Z11current_trxv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11current_trxv
func F__Z11current_trxv(m *base.Module) int32

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20innobase_format_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20innobase_format_namePcmPKc
func F__Z20innobase_format_namePcmPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN11ha_innobase29init_table_handle_for_HANDLEREv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase29init_table_handle_for_HANDLEREv
func F__ZN11ha_innobase29init_table_handle_for_HANDLEREv(m *base.Module, l0 int32)

//go:linkname F__ZNK11ha_innobase12get_row_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11ha_innobase12get_row_typeEv
func F__ZNK11ha_innobase12get_row_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t
func F__Z22innobase_build_v_templPK5TABLEPK12dict_table_tP17dict_vcol_templ_tPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase8info_lowEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase8info_lowEjb
func F__ZN11ha_innobase8info_lowEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17innobase_strnxfrmPK15charset_info_stPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17innobase_strnxfrmPK15charset_info_stPKhm
func F__Z17innobase_strnxfrmPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28innobase_fts_text_cmp_prefixPKvS0_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28innobase_fts_text_cmp_prefixPKvS0_S0_
func F__Z28innobase_fts_text_cmp_prefixPKvS0_S0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t
func F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase21innobase_lock_autoincEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11ha_innobase21innobase_lock_autoincEv
func F__ZN11ha_innobase21innobase_lock_autoincEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase19change_active_indexEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase19change_active_indexEj
func F__ZN11ha_innobase19change_active_indexEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE
func F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m
func F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t
func F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m *base.Module) int32

//go:linkname F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb
func F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16end_of_statementP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16end_of_statementP5trx_t
func F__ZL16end_of_statementP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN11ha_innobase17get_error_messageEiP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11ha_innobase17get_error_messageEiP6String
func F__ZN11ha_innobase17get_error_messageEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE
func F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE
func F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m *base.Module, l0 int32)

//go:linkname F__Z37innobase_report_computed_value_failedP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z37innobase_report_computed_value_failedP8dtuple_t
func F__Z37innobase_report_computed_value_failedP8dtuple_t(m *base.Module, l0 int32)

//go:linkname F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb
func F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z7ib_errfP3THD14ib_log_level_tjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z7ib_errfP3THD14ib_log_level_tjPKcz
func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Transparent_file9init_buffEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Transparent_file9init_buffEi
func F__ZN16Transparent_file9init_buffEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Transparent_file9read_nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Transparent_file9read_nextEv
func F__ZN16Transparent_file9read_nextEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN7ha_tina16find_current_rowEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7ha_tina16find_current_rowEPh
func F__ZN7ha_tina16find_current_rowEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_myrg_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_myrg_extra
func F_myrg_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__myrg_mi_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__myrg_mi_read_record
func F__myrg_mi_read_record(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_myrg_rrnd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_myrg_rrnd
func F_myrg_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN12ha_myisammrg4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_myisammrg4infoEj
func F__ZN12ha_myisammrg4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_
func F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String
func F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19Field_sys_refcursor14update_to_nullEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Field_sys_refcursor14update_to_nullEb
func F__ZN19Field_sys_refcursor14update_to_nullEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_
func F__ZN15sp_cursor_array16ref_count_updateEP3THDRK13Type_ref_nullS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5Inet612ascii_to_fbtEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Inet612ascii_to_fbtEPKcm
func F__ZN5Inet612ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI5Inet420Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8MDL_waitD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8MDL_waitD2Ev
func F__ZN8MDL_waitD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN11MDL_context16try_acquire_lockEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context16try_acquire_lockEP11MDL_request
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context27release_transactional_locksEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context27release_transactional_locksEP3THD
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z12trans_commitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12trans_commitP3THD
func F__Z12trans_commitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE17write_record_dataEPhPb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10JOIN_CACHE17write_record_dataEPhPb
func F__ZN10JOIN_CACHE17write_record_dataEPhPb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_
func F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate
func F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int64

//go:linkname F__ZN19engine_option_value4linkEPPS_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19engine_option_value4linkEPPS_S1_
func F__ZN19engine_option_value4linkEPPS_S1_(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN11Json_writer7add_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer7add_strEPKcm
func F__ZN11Json_writer7add_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Json_writer10add_doubleEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer10add_doubleEd
func F__ZN11Json_writer10add_doubleEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN21rpl_binlog_state_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_baseD2Ev
func F__ZN21rpl_binlog_state_baseD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN17Gtid_index_writer5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Gtid_index_writer5closeEv
func F__ZN17Gtid_index_writer5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby
func F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN20Explain_table_accessD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20Explain_table_accessD2Ev
func F__ZN20Explain_table_accessD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String
func F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Explain_update18print_explain_jsonEP13Explain_queryP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Explain_update18print_explain_jsonEP13Explain_queryP11Json_writerb
func F__ZN14Explain_update18print_explain_jsonEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler26is_traditional_scalar_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler26is_traditional_scalar_typeEv
func F__ZNK12Type_handler26is_traditional_scalar_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st
func F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10String_ptrC2EP4ItemP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10String_ptrC2EP4ItemP6String
func F__ZN10String_ptrC2EP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4VDec3setEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4VDec3setEP4Item
func F__ZN4VDec3setEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item
func F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Time9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Time9to_nativeEP6Nativej
func F__ZNK4Time9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm
func F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4TimeC2EPiPK13st_mysql_timel github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4TimeC2EPiPK13st_mysql_timel
func F__ZN4TimeC2EPiPK13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t
func F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj
func F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition
func F__ZNK12Type_handler43Column_definition_validate_check_constraintEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native
func F__ZNK29Type_handler_timestamp_common31Item_val_native_with_conversionEP3THDP4ItemP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2
func F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21wrong_precision_errorjP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21wrong_precision_errorjP4Itemj
func F__ZL21wrong_precision_errorjP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st
func F__ZNK6String26can_be_safely_converted_toEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Item_composite19illegal_method_callEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Item_composite19illegal_method_callEPKc
func F__ZN14Item_composite19illegal_method_callEPKc(m *base.Module)

//go:linkname F__ZNK10StringPack15rtrimmed_lengthEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10StringPack15rtrimmed_lengthEPKc
func F__ZNK10StringPack15rtrimmed_lengthEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10StringPack6unpackEPhPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10StringPack6unpackEPhPKhS2_j
func F__ZNK10StringPack6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field
func F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj
func F__ZN21Type_handler_geometry26check_types_geom_or_binaryERK25st_mysql_const_lex_stringPKP4Itemjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__ZN20Table_cache_instance25lock_and_check_contentionEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN20Table_cache_instance25lock_and_check_contentionEjj
func F__ZN20Table_cache_instance25lock_and_check_contentionEjj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9tdc_purgeb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9tdc_purgeb
func F__Z9tdc_purgeb(m *base.Module, l0 int32)

//go:linkname F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE
func F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__Z16tdc_remove_tableP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16tdc_remove_tableP3THDPKcS2_
func F__Z16tdc_remove_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi
func F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F__ZN17Table_read_cursor5fetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Table_read_cursor5fetchEv
func F__ZN17Table_read_cursor5fetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Frame_range_n_top18walk_till_non_peerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Frame_range_n_top18walk_till_non_peerEv
func F__ZN17Frame_range_n_top18walk_till_non_peerEv(m *base.Module, l0 int32)

//go:linkname F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit
func F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19sequence_definition18value_type_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19sequence_definition18value_type_handlerEv
func F__ZN19sequence_definition18value_type_handlerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19sequence_definition5writeEP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19sequence_definition5writeEP5TABLEb
func F__ZN19sequence_definition5writeEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb
func F__ZN3THD20free_tmp_table_shareEP15TMP_TABLE_SHAREb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD21open_temporary_tablesEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD21open_temporary_tablesEP10TABLE_LIST
func F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14parse_networksPKcPP6subnetPm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL14parse_networksPKcPP6subnetPm
func F__ZL14parse_networksPKcPP6subnetPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18table_value_constr8optimizeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18table_value_constr8optimizeEP3THD
func F__ZN18table_value_constr8optimizeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Opt_trace_contextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Opt_trace_contextD2Ev
func F__ZN17Opt_trace_contextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer14add_table_nameEPK13st_join_table
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer7add_strEP4Item
func F__ZN11Json_writer7add_strEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16xid_cache_insertP5xid_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16xid_cache_insertP5xid_t
func F__Z16xid_cache_insertP5xid_t(m *base.Module, l0 int32)

//go:linkname F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st
func F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path3setEOS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path3setEOS_
func F__ZN8Sql_path3setEOS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string
func F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Sql_path_instant_setD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Sql_path_instant_setD2Ev
func F__ZN20Sql_path_instant_setD2Ev(m *base.Module, l0 int32)
