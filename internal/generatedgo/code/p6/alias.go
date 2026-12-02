package p6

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

//go:linkname F___wasi_fd_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_write
func F___wasi_fd_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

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

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___lshrti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___lshrti3
func F___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vsnprintf
func F_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F_sched_yield github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sched_yield
func F_sched_yield(m *base.Module)

//go:linkname F_writev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_writev
func F_writev(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___lseek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lseek
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___libc_sigaction github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___libc_sigaction
func F___libc_sigaction(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___block_all_sigs github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___block_all_sigs
func F___block_all_sigs(m *base.Module)

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlmalloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dlmalloc
func F_dlmalloc(m *base.Module, l0 int32) int32

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_strdup
func F_strdup(m *base.Module, l0 int32) int32

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strcpy
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getcwd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getcwd
func F_getcwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sift github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sift
func F_sift(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F___wasilibc_nocwd___wasilibc_unlinkat github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasilibc_nocwd___wasilibc_unlinkat
func F___wasilibc_nocwd___wasilibc_unlinkat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_readlink
func F_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getenv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_getenv
func F_getenv(m *base.Module, l0 int32) int32

//go:linkname F_strchr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strchr
func F_strchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fcntl github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fcntl
func F_fcntl(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fopen
func F_fopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fflush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fflush
func F_fflush(m *base.Module, l0 int32) int32

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mariamem_init_plugin_mark github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mariamem_init_plugin_mark
func F_mariamem_init_plugin_mark(m *base.Module, l0 int32, l1 int32)

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_ftruncate github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___wrap_ftruncate
func F___wrap_ftruncate(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_mmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_mmap
func F___wrap_mmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wrap_munmap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_munmap
func F___wrap_munmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F___abort_message github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___abort_message
func F___abort_message(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32)

//go:linkname F_logAPIs github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_logAPIs
func F_logAPIs(m *base.Module) int32

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm
func F__ZN10__cxxabiv1L18readEncodedPointerEPPKhhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Unwind_RaiseException github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Unwind_RaiseException
func F__Unwind_RaiseException(m *base.Module, l0 int32) int32

//go:linkname F__Unwind_SetGR github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Unwind_SetGR
func F__Unwind_SetGR(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Unwind_GetIP github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Unwind_GetIP
func F__Unwind_GetIP(m *base.Module, l0 int32) int32

//go:linkname F__Unwind_GetLanguageSpecificData github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Unwind_GetLanguageSpecificData
func F__Unwind_GetLanguageSpecificData(m *base.Module, l0 int32) int32

//go:linkname F___cxa_allocate_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_allocate_exception
func F___cxa_allocate_exception(m *base.Module, l0 int32) int32

//go:linkname F___cxa_free_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_free_exception
func F___cxa_free_exception(m *base.Module, l0 int32)

//go:linkname F___cxa_begin_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_begin_catch
func F___cxa_begin_catch(m *base.Module, l0 int32) int32

//go:linkname F___cxa_end_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___cxa_end_catch
func F___cxa_end_catch(m *base.Module)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_uncaught_exceptions github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_uncaught_exceptions
func F___cxa_uncaught_exceptions(m *base.Module) int32

//go:linkname F__ZSt11__terminatePFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt11__terminatePFvvE
func F__ZSt11__terminatePFvvE(m *base.Module, l0 int32)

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

//go:linkname F___uflow github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___uflow
func F___uflow(m *base.Module, l0 int32) int32

//go:linkname F___shgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___shgetc
func F___shgetc(m *base.Module, l0 int32) int32

//go:linkname F_strtoll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strtoll
func F_strtoll(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F___floatscan github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___floatscan
func F___floatscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE21__grow_by_and_replaceEmmmmmmPKw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__212_GLOBAL__N_114make_error_strERKNS_10error_codeENS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212system_errorC2ENS_10error_codeEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212system_errorC2ENS_10error_codeEPKc
func F__ZNSt3__212system_errorC2ENS_10error_codeEPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pthread_cond_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pthread_cond_destroy
func F_pthread_cond_destroy(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__25mutexD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__25mutexD2Ev
func F__ZNSt3__25mutexD2Ev(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_trywrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___pthread_rwlock_trywrlock
func F___pthread_rwlock_trywrlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_wrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_wrlock
func F___pthread_rwlock_wrlock(m *base.Module, l0 int32)

//go:linkname F___pthread_rwlock_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_rwlock_unlock
func F___pthread_rwlock_unlock(m *base.Module, l0 int32)

//go:linkname F___pthread_rwlock_tryrdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_rwlock_tryrdlock
func F___pthread_rwlock_tryrdlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_rdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_rdlock
func F___pthread_rwlock_rdlock(m *base.Module, l0 int32)

//go:linkname F___pthread_join github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_join
func F___pthread_join(m *base.Module, l0 int32) int32

//go:linkname F_clock_nanosleep github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_clock_nanosleep
func F_clock_nanosleep(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt16nested_exceptionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt16nested_exceptionD2Ev
func F__ZNSt16nested_exceptionD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state9set_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__217__assoc_sub_state9set_valueEv
func F__ZNSt3__217__assoc_sub_state9set_valueEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state24set_value_at_thread_exitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__217__assoc_sub_state24set_value_at_thread_exitEv
func F__ZNSt3__217__assoc_sub_state24set_value_at_thread_exitEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215__thread_structC2Ev
func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__215__thread_structD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__thread_structD2Ev
func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__215__thread_struct25notify_all_at_thread_exitEPNS_18condition_variableEPNS_5mutexE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__215__thread_struct25notify_all_at_thread_exitEPNS_18condition_variableEPNS_5mutexE
func F__ZNSt3__215__thread_struct25notify_all_at_thread_exitEPNS_18condition_variableEPNS_5mutexE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_oneEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218condition_variable10notify_oneEv
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex8try_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__25mutex8try_lockEv
func F__ZNSt3__25mutex8try_lockEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26chrono12system_clock3nowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26chrono12system_clock3nowEv
func F__ZNSt3__26chrono12system_clock3nowEv(m *base.Module) int64

//go:linkname F__ZNSt3__26chrono12steady_clock3nowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26chrono12steady_clock3nowEv
func F__ZNSt3__26chrono12steady_clock3nowEv(m *base.Module) int64

//go:linkname F__ZN7Manager4emitE5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7Manager4emitE5Frame
func F__ZN7Manager4emitE5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32)

//go:linkname F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZN7Manager11monitorLoopEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7Manager11monitorLoopEv
func F__ZN7Manager11monitorLoopEv(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager5admitEP7Session github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7Manager5admitEP7Session
func F__ZN7Manager5admitEP7Session(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager6finishEP7Sessionjb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager6finishEP7Sessionjb
func F__ZN7Manager6finishEP7Sessionjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_fcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fcvt
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32

//go:linkname F_dtoa github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_dtoa
func F_dtoa(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_int10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_int10_to_str
func F_int10_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_sort_utf16_nopad github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_hash_sort_utf16_nopad
func F_my_hash_sort_utf16_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_wildcmp_uca_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_wildcmp_uca_impl
func F_my_wildcmp_uca_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_coll_init_uca github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_coll_init_uca
func F_my_coll_init_uca(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_ucs2
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_strnncollsp_onelevel_utf8mb3
func F_my_uca_strnncollsp_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnncollsp_nchars_onelevel_utf8mb3
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_strnxfrm_onelevel_utf8mb4
func F_my_uca_strnxfrm_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_uca_strnxfrm_nopad_onelevel_utf8mb4
func F_my_uca_strnxfrm_nopad_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_utf32
func F_my_uca_scanner_next_utf32(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_pad_trim_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_scanner_next_pad_trim_utf32
func F_my_uca_scanner_next_pad_trim_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_my_copy_fix_mb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_copy_fix_mb
func F_my_copy_fix_mb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wait_for_free_space github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wait_for_free_space
func F_wait_for_free_space(m *base.Module, l0 int32, l1 int32)

//go:linkname F_dirname_part github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_dirname_part
func F_dirname_part(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strnmov github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strnmov
func F_strnmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_load_path github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_load_path
func F_my_load_path(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_readlink
func F_my_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_open_parent_dir_nosymlinks github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_open_parent_dir_nosymlinks
func F_my_open_parent_dir_nosymlinks(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_interval_timer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_interval_timer
func F_my_interval_timer(m *base.Module) int64

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_virtual_mem_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_virtual_mem_commit
func F_my_virtual_mem_commit(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_alloc_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_alloc_dynamic
func F_alloc_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_set_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_set_dynamic
func F_set_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_mem_root_dynamic_array_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mem_root_dynamic_array_init
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_my_hash_sort github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_hash_sort
func F_my_hash_sort(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_my_hash_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hash_element
func F_my_hash_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strxmov github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_strxmov
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___pthread_once github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_once
func F___pthread_once(m *base.Module)

//go:linkname F_my_casefold_ujis github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_casefold_ujis
func F_my_casefold_ujis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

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

//go:linkname F_my_collation_get_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_collation_get_by_name
func F_my_collation_get_by_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

//go:linkname F_my_thread_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_thread_init
func F_my_thread_init(m *base.Module) int32

//go:linkname F_set_mysys_var github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_set_mysys_var
func F_set_mysys_var(m *base.Module, l0 int32)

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

//go:linkname F_my_string_repertoire github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_string_repertoire
func F_my_string_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_convert_using_func github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_convert_using_func
func F_my_convert_using_func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_collations_equal_on_repertoire github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_collations_equal_on_repertoire
func F_my_collations_equal_on_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_vsnprintf_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_vsnprintf_ex
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_fprintf
func F_my_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strncpy
func F_strncpy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_X509_STORE_add_crl github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_STORE_add_crl
func F_wolfSSL_X509_STORE_add_crl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_IsTLS github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_IsTLS
func F_IsTLS(m *base.Module, l0 int32) int32

//go:linkname F_IsAtLeastTLSv1_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_IsAtLeastTLSv1_2
func F_IsAtLeastTLSv1_2(m *base.Module, l0 int32) int32

//go:linkname F_IsAtLeastTLSv1_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_IsAtLeastTLSv1_3
func F_IsAtLeastTLSv1_3(m *base.Module, l0 int32) int32

//go:linkname F_AllocateSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_AllocateSuites
func F_AllocateSuites(m *base.Module, l0 int32) int32

//go:linkname F_InitSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitSuites
func F_InitSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32)

//go:linkname F_FreeCiphersSide github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeCiphersSide
func F_FreeCiphersSide(m *base.Module, l0 int32)

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Free_HS_Hashes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_Free_HS_Hashes
func F_Free_HS_Hashes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ReinitSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ReinitSSL
func F_ReinitSSL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeArrays github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_FreeArrays
func F_FreeArrays(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeAsyncCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_FreeAsyncCtx
func F_FreeAsyncCtx(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_ShrinkInputBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ShrinkInputBuffer
func F_ShrinkInputBuffer(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeHandshakeResources github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeHandshakeResources
func F_FreeHandshakeResources(m *base.Module, l0 int32)

//go:linkname F_FreeSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL
func F_FreeSSL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_HashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HashOutput
func F_HashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_EarlySanityCheckMsgReceived github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_EarlySanityCheckMsgReceived
func F_EarlySanityCheckMsgReceived(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_CipherRequires github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CipherRequires
func F_CipherRequires(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_MatchDomainName github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MatchDomainName
func F_MatchDomainName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SetupStoreCtxCallback github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SetupStoreCtxCallback
func F_SetupStoreCtxCallback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_DoHandShakeMsgType github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DoHandShakeMsgType
func F_DoHandShakeMsgType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_AddPacketInfo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddPacketInfo
func F_AddPacketInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_HandleTlsResumption github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_HandleTlsResumption
func F_HandleTlsResumption(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_MatchSuite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_MatchSuite
func F_MatchSuite(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SendFatalAlertOnly github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendFatalAlertOnly
func F_SendFatalAlertOnly(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ChachaAEADDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ChachaAEADDecrypt
func F_ChachaAEADDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TimingPadVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_TimingPadVerify
func F_TimingPadVerify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_DoApplicationData github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DoApplicationData
func F_DoApplicationData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ProcessReply github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ProcessReply
func F_ProcessReply(m *base.Module, l0 int32) int32

//go:linkname F_GetInputData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_GetInputData
func F_GetInputData(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_RetrySendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_RetrySendAlert
func F_RetrySendAlert(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ERR_reason_error_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ERR_reason_error_string
func F_wolfSSL_ERR_reason_error_string(m *base.Module, l0 int32) int32

//go:linkname F_SendClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendClientHello
func F_SendClientHello(m *base.Module, l0 int32) int32

//go:linkname F_SetKeysSide github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SetKeysSide
func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BuildTlsFinished github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_BuildTlsFinished
func F_BuildTlsFinished(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_Push github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_Push
func F_TLSX_Push(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_UseSupportedCurve
func F_TLSX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_PopulateSupportedGroups github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_PopulateSupportedGroups
func F_TLSX_PopulateSupportedGroups(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_AddEmptyRenegotiationInfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_AddEmptyRenegotiationInfo
func F_TLSX_AddEmptyRenegotiationInfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_SignatureAlgorithms_New github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_TLSX_SignatureAlgorithms_New
func F_TLSX_SignatureAlgorithms_New(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_SignatureAlgorithms_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_SignatureAlgorithms_FreeAll
func F_TLSX_SignatureAlgorithms_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_KeyShare_DeriveSecret github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_KeyShare_DeriveSecret
func F_TLSX_KeyShare_DeriveSecret(m *base.Module, l0 int32) int32

//go:linkname F_TLSX_PopulateExtensions github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_PopulateExtensions
func F_TLSX_PopulateExtensions(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_WriteRequest github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_TLSX_WriteRequest
func F_TLSX_WriteRequest(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_Write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Write
func F_TLSX_Write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TLSX_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Parse
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F___fseeko github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___fseeko
func F___fseeko(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F_fseek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fseek
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_CIPHER_CTX_new
func F_wolfSSL_EVP_CIPHER_CTX_new(m *base.Module) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_EVP_CIPHER_CTX_free
func F_wolfSSL_EVP_CIPHER_CTX_free(m *base.Module, l0 int32)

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

//go:linkname F_wolfSSL_RSA_sign_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_RSA_sign_mgf
func F_wolfSSL_RSA_sign_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ECDSA_SIG_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ECDSA_SIG_free
func F_wolfSSL_ECDSA_SIG_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_verify_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_verify_mgf
func F_wolfSSL_RSA_verify_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wolfSSL_ECDSA_do_verify github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_ECDSA_do_verify
func F_wolfSSL_ECDSA_do_verify(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_To_Der_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_To_Der_ex
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BN_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_BN_free
func F_wolfSSL_BN_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfssl_evp_digest_pk_final github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_evp_digest_pk_final
func F_wolfssl_evp_digest_pk_final(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_MD_CTX_cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_MD_CTX_cleanup
func F_wolfSSL_EVP_MD_CTX_cleanup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_get_cipherbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_get_cipherbyname
func F_wolfSSL_EVP_get_cipherbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_HMAC_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_HMAC_Init
func F_wolfSSL_HMAC_Init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_CertManagerNew_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CertManagerNew_ex
func F_wolfSSL_CertManagerNew_ex(m *base.Module, l0 int32) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_CTX_free
func F_wolfSSL_CTX_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ProcessFile github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ProcessFile
func F_ProcessFile(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_UnloadCertsKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_UnloadCertsKeys
func F_wolfSSL_UnloadCertsKeys(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_free
func F_wolfSSL_X509_free(m *base.Module, l0 int32)

//go:linkname F_add_to_ca_names_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_add_to_ca_names_list
func F_add_to_ca_names_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_STORE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_free
func F_wolfSSL_X509_STORE_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_CTX_check_private_key github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CTX_check_private_key
func F_wolfSSL_CTX_check_private_key(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2txt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_OBJ_obj2txt
func F_wolfSSL_OBJ_obj2txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_sk_ASN1_OBJECT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_sk_ASN1_OBJECT_free
func F_wolfSSL_sk_ASN1_OBJECT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_free
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32)

//go:linkname F_SetRsaExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SetRsaExternal
func F_SetRsaExternal(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_PEM_write_bio_RSA_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_PEM_write_bio_RSA_PUBKEY
func F_wolfSSL_PEM_write_bio_RSA_PUBKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_der_write_to_bio_as_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_der_write_to_bio_as_pem
func F_der_write_to_bio_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_der_write_to_file_as_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_der_write_to_file_as_pem
func F_der_write_to_file_as_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pem_read_bio_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pem_read_bio_key
func F_pem_read_bio_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_BIO_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_read
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_read_file github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_read_file
func F_wolfssl_read_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_der_to_enc_pem_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_der_to_enc_pem_alloc
func F_der_to_enc_pem_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfssl_ec_group_d2i github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_ec_group_d2i
func F_wolfssl_ec_group_d2i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ec_point_convert_to_affine github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_convert_to_affine
func F_ec_point_convert_to_affine(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pem_read_data github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pem_read_data
func F_pem_read_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_BIO_get_len github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_BIO_get_len
func F_wolfSSL_BIO_get_len(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CTX_new github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_CTX_new
func F_wolfSSL_CTX_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_accept github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_accept
func F_wolfSSL_accept(m *base.Module, l0 int32) int32

//go:linkname F__Rehandshake github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Rehandshake
func F__Rehandshake(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CTX_load_verify_locations_compat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CTX_load_verify_locations_compat
func F_wolfSSL_CTX_load_verify_locations_compat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_CTX_use_certificate_chain_file github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CTX_use_certificate_chain_file
func F_wolfSSL_CTX_use_certificate_chain_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_ctx_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_ctx_set_tmp_dh
func F_wolfssl_ctx_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_CTX_set_cipher_list github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CTX_set_cipher_list
func F_wolfSSL_CTX_set_cipher_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_parse_cipher_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_parse_cipher_list
func F_wolfSSL_parse_cipher_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSLv23_client_method github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSLv23_client_method
func F_wolfSSLv23_client_method(m *base.Module) int32

//go:linkname F_ssl_set_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ssl_set_bio
func F_ssl_set_bio(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_CertSetupCbWrapper github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CertSetupCbWrapper
func F_CertSetupCbWrapper(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_OPENSSL_init_ssl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_OPENSSL_init_ssl
func F_wolfSSL_OPENSSL_init_ssl(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_set_curves_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_set_curves_list
func F_set_curves_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_set_write_buf_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_BIO_set_write_buf_size
func F_wolfSSL_BIO_set_write_buf_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_get_ext_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_X509_get_ext_count
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_X509NameHash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_X509NameHash
func F_X509NameHash(m *base.Module, l0 int32) int32

//go:linkname F_MatchNameConstraint github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MatchNameConstraint
func F_MatchNameConstraint(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_NAME_print_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_NAME_print_ex
func F_wolfSSL_X509_NAME_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_X509PrintSignature_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_X509PrintSignature_ex
func F_X509PrintSignature_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_d2i_X509_CRL_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_X509_CRL_bio
func F_wolfSSL_d2i_X509_CRL_bio(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_read_bio_X509_CRL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_PEM_read_bio_X509_CRL
func F_wolfSSL_PEM_read_bio_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_NAME_add_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_NAME_add_entry
func F_wolfSSL_X509_NAME_add_entry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_i2d_X509_NAME github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_i2d_X509_NAME
func F_wolfSSL_i2d_X509_NAME(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_NAME_ENTRY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_NAME_ENTRY_free
func F_wolfSSL_X509_NAME_ENTRY_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_x509_name_entry_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_x509_name_entry_set
func F_wolfssl_x509_name_entry_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wolfSSL_X509_check_host github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_check_host
func F_wolfSSL_X509_check_host(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_X509_check_ip_asc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_X509_check_ip_asc
func F_wolfSSL_X509_check_ip_asc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_STORE_CTX_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_STORE_CTX_new_ex
func F_wolfSSL_X509_STORE_CTX_new_ex(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_STORE_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_CTX_free
func F_wolfSSL_X509_STORE_CTX_free(m *base.Module, l0 int32)

//go:linkname F_DeriveTls13Keys github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DeriveTls13Keys
func F_DeriveTls13Keys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DecryptTls13 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DecryptTls13
func F_DecryptTls13(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_BuildTls13Message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildTls13Message
func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_SendTls13ServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendTls13ServerHello
func F_SendTls13ServerHello(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DoTls13HandShakeMsg github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DoTls13HandShakeMsg
func F_DoTls13HandShakeMsg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SendTls13Certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_SendTls13Certificate
func F_SendTls13Certificate(m *base.Module, l0 int32) int32

//go:linkname F_SendTls13CertificateVerify github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SendTls13CertificateVerify
func F_SendTls13CertificateVerify(m *base.Module, l0 int32) int32

//go:linkname F_SendTls13Finished github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SendTls13Finished
func F_SendTls13Finished(m *base.Module, l0 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_AesDecrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesDecrypt_C
func F_AesDecrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesGcmDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesGcmDecrypt
func F_wc_AesGcmDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SizeASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SizeASN_Items
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_DecodeAsymKey_Assign github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeAsymKey_Assign
func F_DecodeAsymKey_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_GetPubX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_GetPubX509
func F_wc_GetPubX509(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_DecodeCertInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DecodeCertInternal
func F_DecodeCertInternal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ConfirmSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ConfirmSignature
func F_ConfirmSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_AddSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AddSignature
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeAnyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_MakeAnyCert
func F_MakeAnyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_SetNameFromDcert github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SetNameFromDcert
func F_SetNameFromDcert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_BuildEccKeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_BuildEccKeyDer
func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_MakeCRL_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_MakeCRL_ex
func F_wc_MakeCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F_wc_SignCRL_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_SignCRL_ex
func F_wc_SignCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_DesSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DesSetKey
func F_DesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wc_Des3_CbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Des3_CbcDecrypt
func F_wc_Des3_CbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pow github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pow
func F_pow(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_curve_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_curve_free
func F_wc_ecc_curve_free(m *base.Module, l0 int32)

//go:linkname F__ecc_is_point github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ecc_is_point
func F__ecc_is_point(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ecc_make_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ecc_make_key_ex
func F__ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_sign_hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_sign_hash_ex
func F_wc_ecc_sign_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_verify_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_verify_hash
func F_wc_ecc_verify_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_GetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_GetErrorString
func F_wc_GetErrorString(m *base.Module, l0 int32) int32

//go:linkname F_wc_HmacSetKey_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacSetKey_ex
func F_wc_HmacSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_HmacFree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_HmacFree
func F_wc_HmacFree(m *base.Module, l0 int32)

//go:linkname F_wc_HmacUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacUpdate
func F_wc_HmacUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_HmacKeyHashUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HmacKeyHashUpdate
func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HmacFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HmacFinal
func F_wc_HmacFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_HmacInit github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacInit
func F_wc_HmacInit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HKDF_Extract_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Extract_ex
func F_wc_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_HKDF_Expand_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Expand_ex
func F_wc_HKDF_Expand_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F_wc_Md5Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Copy
func F_wc_Md5Copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_PKCS12_new_ex
func F_wc_PKCS12_new_ex(m *base.Module, l0 int32) int32

//go:linkname F_wc_PKCS12_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PKCS12_free
func F_wc_PKCS12_free(m *base.Module, l0 int32)

//go:linkname F_wc_d2i_PKCS12 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_d2i_PKCS12
func F_wc_d2i_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Hash_df github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Hash_df
func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__InitRng
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_rng_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_rng_free
func F_wc_rng_free(m *base.Module, l0 int32)

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_FreeRsaKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_FreeRsaKey
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32

//go:linkname F_RsaMGF1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_RsaMGF1
func F_RsaMGF1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_RsaSSL_VerifyInline github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_VerifyInline
func F_wc_RsaSSL_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_RsaPSS_VerifyInline github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_RsaPSS_VerifyInline
func F_wc_RsaPSS_VerifyInline(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaPSS_CheckPadding_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_RsaPSS_CheckPadding_ex2
func F_wc_RsaPSS_CheckPadding_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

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

//go:linkname F_wc_InitSha224 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_InitSha224
func F_wc_InitSha224(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha224Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Sha224Copy
func F_wc_Sha224Copy(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_wc_InitSha512_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_InitSha512_2
func F_wc_InitSha512_2(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha512_3
func F_wc_InitSha512_3(m *base.Module, l0 int32) int32

//go:linkname F_wolfCrypt_Cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfCrypt_Cleanup
func F_wolfCrypt_Cleanup(m *base.Module) int32

//go:linkname F_wc_ReadDirFirst github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ReadDirFirst
func F_wc_ReadDirFirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ReadDirNext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ReadDirNext
func F_wc_ReadDirNext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_wc_Tls13_HKDF_Expand_Label_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Tls13_HKDF_Expand_Label_ex
func F_wc_Tls13_HKDF_Expand_Label_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F_sp_init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_init
func F_sp_init(m *base.Module, l0 int32) int32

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

//go:linkname F_sp_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_set
func F_sp_set(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_add
func F_sp_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_sub
func F_sp_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_div_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_div_2
func F_sp_div_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__sp_mod
func F__sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_sqr
func F_sp_sqr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_tohex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_tohex
func F_sp_tohex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_prime_is_prime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_prime_is_prime_ex
func F_sp_prime_is_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_4096_mul_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_4096_mul_81
func F_sp_4096_mul_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_json_string_set_str github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_string_set_str
func F_json_string_set_str(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_json_handle_esc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_handle_esc
func F_json_handle_esc(m *base.Module, l0 int32) int32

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

//go:linkname F_json_skip_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_skip_key
func F_json_skip_key(m *base.Module, l0 int32) int32

//go:linkname F_json_key_matches github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_key_matches
func F_json_key_matches(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_find_path github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_find_path
func F_json_find_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_unescape github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_unescape
func F_json_unescape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_getopt_ll_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_ll_limit_value
func F_getopt_ll_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_getopt_ull_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_getopt_ull_limit_value
func F_getopt_ull_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_my_multi_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_multi_malloc_large github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc_large
func F_my_multi_malloc_large(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_seek
func F_my_seek(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int64

//go:linkname F_my_tell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_tell
func F_my_tell(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_open_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_open_cached_file
func F_open_cached_file(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_close_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_close_cached_file
func F_close_cached_file(m *base.Module, l0 int32)

//go:linkname F_my_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pread
func F_my_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_my_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_pwrite
func F_my_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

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

//go:linkname F_remove_io_thread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_remove_io_thread
func F_remove_io_thread(m *base.Module, l0 int32)

//go:linkname F_my_b_safe_write github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_b_safe_write
func F_my_b_safe_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_init_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_init_tree
func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_reset_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_reset_tree
func F_reset_tree(m *base.Module, l0 int32)

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_record_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_tree_record_pos
func F_tree_record_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F_simple_key_cache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_simple_key_cache_read
func F_simple_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_find_key_block github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_find_key_block
func F_find_key_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_unlink_hash_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_unlink_hash_1
func F_unlink_hash_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_key_cache_write github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_key_cache_write
func F_key_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_dpointer
func F__mi_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_queue
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_delete_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_queue
func F_delete_queue(m *base.Module, l0 int32)

//go:linkname F_insert_at github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_insert_at
func F_insert_at(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_queue_remove github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_queue_remove
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__downheap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__downheap
func F__downheap(m *base.Module, l0 int32, l1 int32)

//go:linkname F__mi_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_make_key
func F__mi_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__mi_read_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_read_cache
func F__mi_read_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_pack
func F__mi_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_update_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_update_dynamic_record_1
func F_update_dynamic_record_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_ck_delete
func F__mi_ck_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_ft_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ft_get_word
func F_ft_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ft_simple_get_word
func F_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ft_parse_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ft_parse_init
func F_ft_parse_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ft_parse
func F_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ftparser_call_deinitializer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ftparser_call_deinitializer
func F_ftparser_call_deinitializer(m *base.Module, l0 int32)

//go:linkname F_my_msync github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_msync
func F_my_msync(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_test_if_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_test_if_changed
func F__mi_test_if_changed(m *base.Module, l0 int32) int32

//go:linkname F_mi_status github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_status
func F_mi_status(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_reset
func F_mi_reset(m *base.Module, l0 int32) int32

//go:linkname F__mi_pack_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_pack_get_block_info
func F__mi_pack_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F_copy_decode_table_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_copy_decode_table_1
func F_copy_decode_table_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wake_up_waiters github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wake_up_waiters
func F_wake_up_waiters(m *base.Module, l0 int32)

//go:linkname F_rtree_find_req github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_rtree_find_req
func F_rtree_find_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_read github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_state_info_read
func F_mi_state_info_read(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_state_info_write
func F_mi_state_info_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rkey
func F_mi_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_print_key
func F__mi_print_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_redel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_redel
func F_my_redel(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_b_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_b_pread
func F_my_b_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_my_handler_delete_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_handler_delete_with_symlink
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_copy
func F_my_copy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_chk_index_down_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_chk_index_down_1
func F_chk_index_down_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_sort_insert_key_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_insert_key_1
func F_sort_insert_key_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_flush_pending_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pending_blocks
func F_flush_pending_blocks(m *base.Module, l0 int32) int32

//go:linkname F_mi_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_delete_all_rows
func F_mi_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_mi_update github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mi_update
func F_mi_update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_killed_ptr
func F_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_mi_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_check_print_warning
func F_mi_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9ha_myisam4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9ha_myisam4infoEj
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param
func F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb
func F__ZN9ha_myisam6repairEP3THDR22st_handler_check_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9ha_myisam14enable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9ha_myisam14enable_indexesE6BitmapILj64EEb
func F__ZN9ha_myisam14enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_lf_dynarray_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_dynarray_destroy
func F_lf_dynarray_destroy(m *base.Module, l0 int32)

//go:linkname F_lf_dynarray_lvalue github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lf_dynarray_lvalue
func F_lf_dynarray_lvalue(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_pinbox_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_lf_pinbox_free
func F_lf_pinbox_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS
func F__ZL17initialize_bucketP10st_lf_hashPP8LF_SLISTjP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E
func F__ZL6l_findPP8LF_SLISTPK15charset_info_stjPKhmP6CURSORP7LF_PINSPFcPvSB_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_ft_simple_get_word
func F_maria_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_find_block github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_find_block
func F_find_block(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_make_lock_and_pin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_lock_and_pin
func F_make_lock_and_pin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_read_block github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_read_block
func F_read_block(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_delete_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pagecache_delete_pages
func F_pagecache_delete_pages(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_flush_pagecache_blocks_with_filter github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pagecache_blocks_with_filter
func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_pagecache_file_set_null_hooks github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pagecache_file_set_null_hooks
func F_pagecache_file_set_null_hooks(m *base.Module, l0 int32)

//go:linkname F__ma_unmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unmap_file
func F__ma_unmap_file(m *base.Module, l0 int32)

//go:linkname F__ma_reset_history github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_reset_history
func F__ma_reset_history(m *base.Module, l0 int32)

//go:linkname F_my_rnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_rnd
func F_my_rnd(m *base.Module, l0 int32) float64

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_redo_not_needed_for_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_redo_not_needed_for_page
func F__ma_redo_not_needed_for_page(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32

//go:linkname F_ma_service_thread_control_end github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ma_service_thread_control_end
func F_ma_service_thread_control_end(m *base.Module, l0 int32)

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_reset_full_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_reset_full_page_bits
func F__ma_bitmap_reset_full_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_bitmap_set_full_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_bitmap_set_full_page_bits
func F__ma_bitmap_set_full_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_new
func F__ma_new(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_kpointer
func F__ma_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_dpointer
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ck_write
func F__ma_ck_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_log_split github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_log_split
func F__ma_log_split(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ma_log_change github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_log_change
func F__ma_log_change(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_add_key github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_rtree_add_key
func F_maria_rtree_add_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_apply_undo_key_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_apply_undo_key_delete
func F__ma_apply_undo_key_delete(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ma_read_block_record2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_read_block_record2
func F__ma_read_block_record2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_read_next_extent github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_read_next_extent
func F_read_next_extent(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_apply_redo_purge_row_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_apply_redo_purge_row_head_or_tail
func F__ma_apply_redo_purge_row_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_translog_first_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_translog_first_file
func F_translog_first_file(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_translog_get_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_get_page
func F_translog_get_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_create_new_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_create_new_file
func F_translog_create_new_file(m *base.Module) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_check_skipped_lsn github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_check_skipped_lsn
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_translog_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_translog_sync
func F_translog_sync(m *base.Module)

//go:linkname F_translog_soft_sync_start github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_soft_sync_start
func F_translog_soft_sync_start(m *base.Module)

//go:linkname F__ma_update_state_lsns github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_update_state_lsns
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_maria_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_lock_database
func F_maria_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_set_uuid github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_set_uuid
func F__ma_set_uuid(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_my_sleep github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_sleep
func F_my_sleep(m *base.Module, l0 int32)

//go:linkname F__ma_read_static_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_read_static_record
func F__ma_read_static_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_state_info_write_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_state_info_write_sub
func F__ma_state_info_write_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_set_data_pagecache_callbacks github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_set_data_pagecache_callbacks
func F__ma_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pack
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_write_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_write_dynamic_record_2
func F_write_dynamic_record_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_update_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_update_dynamic_record_2
func F_update_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ma_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_get_block_info
func F__ma_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_make_key
func F__ma_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_sync_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_sync_table_files
func F__ma_sync_table_files(m *base.Module, l0 int32) int32

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_update_tmp_file_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_update_tmp_file_size
func F__ma_update_tmp_file_size(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F_write_key_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_write_key_2
func F_write_key_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rprev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_rprev
func F_maria_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_chk_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_chk_key
func F_maria_chk_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_chk_index_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_chk_index_2
func F_chk_index_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_maria_repair github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_repair
func F_maria_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_filecopy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_filecopy
func F_maria_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_protect_against_repair_crash github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_protect_against_repair_crash
func F_protect_against_repair_crash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sort_one_index_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sort_one_index_2
func F_sort_one_index_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_maria_repair_by_sort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_repair_by_sort
func F_maria_repair_by_sort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_repair_parallel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_repair_parallel
func F_maria_repair_parallel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_update_state_info
func F_maria_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rrnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_rrnd
func F_maria_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_print_info
func F__ma_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_check_print_warning
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8ha_maria4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8ha_maria4infoEj
func F__ZN8ha_maria4infoEj(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_my_message_sql github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_message_sql
func F_my_message_sql(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_
func F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN19Sql_condition_itemsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sql_condition_itemsD2Ev
func F__ZN19Sql_condition_itemsD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN13Sql_conditionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Sql_conditionD2Ev
func F__ZN13Sql_conditionD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z19is_secure_file_pathPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19is_secure_file_pathPc
func F__Z19is_secure_file_pathPc(m *base.Module, l0 int32) int32

//go:linkname F_init_embedded_server github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_init_embedded_server
func F_init_embedded_server(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__225__throw_bad_function_callB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__225__throw_bad_function_callB8ne200100Ev
func F__ZNSt3__225__throw_bad_function_callB8ne200100Ev(m *base.Module)

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F___lookup_serv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___lookup_serv
func F___lookup_serv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sprintf
func F_sprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sslconnect github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sslconnect
func F_sslconnect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_find_body github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_body
func F_find_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_str_to_datetime_or_date_body github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_str_to_datetime_or_date_body
func F_str_to_datetime_or_date_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_str_to_datetime_or_date_or_time_body github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_str_to_datetime_or_date_or_time_body
func F_str_to_datetime_or_date_or_time_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_system_gmt_sec github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_system_gmt_sec
func F_my_system_gmt_sec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_time_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_time_to_str
func F_my_time_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_datetime_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_datetime_to_str
func F_my_datetime_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_init_client_errs github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_client_errs
func F_init_client_errs(m *base.Module)

//go:linkname F_mbsrtowcs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mbsrtowcs
func F_mbsrtowcs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_set_mysql_extended_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_set_mysql_extended_error
func F_set_mysql_extended_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_cli_safe_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_cli_safe_read
func F_cli_safe_read(m *base.Module, l0 int32) int32

//go:linkname F_end_server github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_server
func F_end_server(m *base.Module, l0 int32)

//go:linkname F_free_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_free_rows
func F_free_rows(m *base.Module, l0 int32)

//go:linkname F_net_store_length github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_net_store_length
func F_net_store_length(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_mysql_client_plugin_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_client_plugin_init
func F_mysql_client_plugin_init(m *base.Module) int32

//go:linkname F_mysql_load_plugin github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mysql_load_plugin
func F_mysql_load_plugin(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_make_scrambled_password_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_make_scrambled_password_1
func F_my_make_scrambled_password_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_make_scrambled_password_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_make_scrambled_password_2
func F_my_make_scrambled_password_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_internal_str2dec github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_internal_str2dec
func F_internal_str2dec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_do_add github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_do_add
func F_do_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_do_div_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_do_div_mod
func F_do_div_mod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK5Field8set_noteEji github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK5Field8set_noteEji
func F__ZNK5Field8set_noteEji(m *base.Module, l0 int32)

//go:linkname F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx
func F__ZN9Field_num7get_intEPK15charset_info_stPKcmPxyxx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int32

//go:linkname F__ZN5Field15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field15make_send_fieldEP10Send_field
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5Field16fill_cache_fieldEP14st_cache_field github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field16fill_cache_fieldEP14st_cache_field
func F__ZN5Field16fill_cache_fieldEP14st_cache_field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5Field5cloneEP11st_mem_rootP5TABLEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5Field5cloneEP11st_mem_rootP5TABLEl
func F__ZN5Field5cloneEP11st_mem_rootP5TABLEl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE
func F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi
func F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj
func F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Field_enum5storeExb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Field_enum5storeExb
func F__ZN10Field_enum5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZNK5Field6eq_defEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Field6eq_defEPKS_
func F__ZNK5Field6eq_defEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition18fix_attributes_intEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Column_definition18fix_attributes_intEj
func F__ZN17Column_definition18fix_attributes_intEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition33fix_attributes_temporal_with_timeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition33fix_attributes_temporal_with_timeEj
func F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj
func F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Send_fieldC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Send_fieldC2EP3THDP4Item
func F__ZN10Send_fieldC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility
func F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5Field26register_field_in_read_mapEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field26register_field_in_read_mapEv
func F__ZN5Field26register_field_in_read_mapEv(m *base.Module, l0 int32)

//go:linkname F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string
func F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Field17save_in_field_strEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field17save_in_field_strEPS_
func F__ZN5Field17save_in_field_strEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field15do_field_stringEPK10Copy_field github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field15do_field_stringEPK10Copy_field
func F__ZN5Field15do_field_stringEPK10Copy_field(m *base.Module, l0 int32)

//go:linkname F__ZNK5Field23get_identical_copy_funcEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK5Field23get_identical_copy_funcEv
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deflateInit2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateInit2_
func F_deflateInit2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_deflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_deflateEnd
func F_deflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_deflate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_deflate
func F_deflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Filesort_buffer16free_sort_bufferEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Filesort_buffer16free_sort_bufferEv
func F__ZN15Filesort_buffer16free_sort_bufferEv(m *base.Module, l0 int32)

//go:linkname F__ZN9SORT_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9SORT_INFOD2Ev
func F__ZN9SORT_INFOD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition29destroy_record_priority_queueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition29destroy_record_priority_queueEv
func F__ZN12ha_partition29destroy_record_priority_queueEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj
func F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ha_partition7rnd_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition7rnd_endEv
func F__ZN12ha_partition7rnd_endEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition21handle_unordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition21handle_unordered_nextEPhb
func F__ZN12ha_partition21handle_unordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition19handle_ordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition19handle_ordered_nextEPhb
func F__ZN12ha_partition19handle_ordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition18direct_update_rowsEPyS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition18direct_update_rowsEPyS0_
func F__ZN12ha_partition18direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition23direct_delete_rows_initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition23direct_delete_rows_initEv
func F__ZN12ha_partition23direct_delete_rows_initEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type
func F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29setup_transaction_participantPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z29setup_transaction_participantPv
func F__Z29setup_transaction_participantPv(m *base.Module, l0 int32) int32

//go:linkname F__Z17ha_rollback_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ha_rollback_transP3THDb
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_commit_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15ha_commit_transP3THDb
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27commit_checkpoint_notify_haPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z27commit_checkpoint_notify_haPv
func F__Z27commit_checkpoint_notify_haPv(m *base.Module, l0 int32)

//go:linkname F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b
func F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc
func F__Z31ha_check_if_updates_are_ignoredP3THDP10handlertonPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler5cloneEPKcP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler5cloneEPKcP11st_mem_root
func F__ZN7handler5cloneEPKcP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN7handler15ha_keyread_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_keyread_timeEjmyy
func F__ZN7handler15ha_keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

//go:linkname F__ZN7handler25ha_keyread_clustered_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler25ha_keyread_clustered_timeEjmyy
func F__ZN7handler25ha_keyread_clustered_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

//go:linkname F__ZN7handler8ha_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler8ha_closeEv
func F__ZN7handler8ha_closeEv(m *base.Module, l0 int32) int32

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

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keym github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18print_keydup_errorP5TABLEP6st_keym
func F__Z18print_keydup_errorP5TABLEP6st_keym(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7handler11print_errorEim github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler11print_errorEim
func F__ZN7handler11print_errorEim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Binary_string5c_ptrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string5c_ptrEv
func F__ZN13Binary_string5c_ptrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN6String6appendERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6String6appendERKS_
func F__ZN6String6appendERKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7handler11get_dup_keyEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler11get_dup_keyEi
func F__ZN7handler11get_dup_keyEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt
func F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt
func F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler19ha_check_and_repairEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler19ha_check_and_repairEP3THD
func F__ZN7handler19ha_check_and_repairEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb
func F__ZN7handler18ha_disable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb
func F__ZN7handler17ha_enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj
func F__ZL26ha_create_table_from_shareP3THDP11TABLE_SHAREP14HA_CREATE_INFOPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb
func F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler12ha_write_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12ha_write_rowEPKh
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_delete_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler13ha_delete_rowEPKh
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi
func F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__pcre2_xclass_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__pcre2_xclass_8
func F__pcre2_xclass_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pcre2_code_free_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pcre2_code_free_8
func F_pcre2_code_free_8(m *base.Module, l0 int32)

//go:linkname F_do_callout github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_callout
func F_do_callout(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_match_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_match_ref
func F_match_ref(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Arg_comparatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Arg_comparatorD2Ev
func F__ZN14Arg_comparatorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Arg_comparator20set_cmp_func_decimalEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Arg_comparator20set_cmp_func_decimalEP3THD
func F__ZN14Arg_comparator20set_cmp_func_decimalEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Item_in_optimizer8fix_leftEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_in_optimizer8fix_leftEP3THD
func F__ZN17Item_in_optimizer8fix_leftEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21Item_func_case_simple35aggregate_switch_and_when_argumentsEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Item_func_case_simple35aggregate_switch_and_when_argumentsEP3THDb
func F__ZN21Item_func_case_simple35aggregate_switch_and_when_argumentsEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11in_longlongC2EP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11in_longlongC2EP3THDj
func F__ZN11in_longlongC2EP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_cond13neg_argumentsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_cond13neg_argumentsEP3THD
func F__ZN9Item_cond13neg_argumentsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi
func F__Z15fix_escape_itemP3THDP4ItemP6StringbPK15charset_info_stPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEP4Itemij github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Regexp_processor_pcre4execEP4Itemij
func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item7val_strEP6StringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item7val_strEP6StringS1_PK15charset_info_st
func F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item20val_string_from_realEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item20val_string_from_realEP6String
func F__ZN4Item20val_string_from_realEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item16val_int_from_strEPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item16val_int_from_strEPi
func F__ZN4Item16val_int_from_strEPi(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item22safe_charset_converterEP3THDPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item22safe_charset_converterEP3THDPK15charset_info_st
func F__ZN4Item22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine
func F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item19locale_from_val_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item19locale_from_val_strEv
func F__ZN4Item19locale_from_val_strEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext
func F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string
func F__ZN7Item_sp17init_result_fieldEP3THDjjPbP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Item_intC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Item_intC2EP3THDPKcm
func F__ZN8Item_intC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_decimalC2EP3THDxb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_decimalC2EP3THDxb
func F__ZN12Item_decimalC2EP3THDxb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_
func F__ZN10Item_param7set_strEPKcmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17mark_as_dependentP3THDP13st_select_lexS2_P10Item_identS4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL17mark_as_dependentP3THDP13st_select_lexS2_P10Item_identS4_b
func F__ZL17mark_as_dependentP3THDP13st_select_lexS2_P10Item_identS4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex
func F__ZL31resolve_ref_in_select_and_groupP3THDP10Item_identP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root
func F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item17save_int_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item17save_int_in_fieldEP5Fieldb
func F__ZN4Item17save_int_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_date_literalC2EP3THDPK4Date github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_date_literalC2EP3THDPK4Date
func F__ZN17Item_date_literalC2EP3THDPK4Date(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex
func F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex
func F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info
func F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_crc32c github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_crc32c
func F_my_crc32c(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_func_replace_oracleD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN24Item_func_replace_oracleD2Ev
func F__ZN24Item_func_replace_oracleD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_argsC2EP3THDPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_argsC2EP3THDPKS_
func F__ZN9Item_argsC2EP3THDPKS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_intEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func35check_argument_types_can_return_intEjj
func F__ZNK9Item_func35check_argument_types_can_return_intEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_strEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK9Item_func35check_argument_types_can_return_strEjj
func F__ZNK9Item_func35check_argument_types_can_return_strEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func15quick_fix_fieldEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func15quick_fix_fieldEv
func F__ZN9Item_func15quick_fix_fieldEv(m *base.Module, l0 int32)

//go:linkname F__ZN9Item_func20eval_not_null_tablesEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_func20eval_not_null_tablesEPv
func F__ZN9Item_func20eval_not_null_tablesEPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE
func F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_func5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_func5printEP6String15enum_query_type
func F__ZN9Item_func5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN15Item_func_minus17fix_unsigned_flagEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Item_func_minus17fix_unsigned_flagEv
func F__ZN15Item_func_minus17fix_unsigned_flagEv(m *base.Module, l0 int32)

//go:linkname F__ZNK14user_var_entry7val_strEPbP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK14user_var_entry7val_strEPbP6Stringj
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14user_var_entry11val_decimalEPbP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14user_var_entry11val_decimalEPbP10my_decimal
func F__ZN14user_var_entry11val_decimalEPbP10my_decimal(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_set_user_var5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_set_user_var5checkEb
func F__ZN22Item_func_set_user_var5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_set_user_var6updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var6updateEv
func F__ZN22Item_func_set_user_var6updateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD
func F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15LEX_MASTER_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15LEX_MASTER_INFOD2Ev
func F__ZN15LEX_MASTER_INFOD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN24Item_func_spatial_relateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN24Item_func_spatial_relateD2Ev
func F__ZN24Item_func_spatial_relateD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE
func F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F___strftime_l github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___strftime_l
func F___strftime_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc
func F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji
func F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedIyEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_
func F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_
func F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj
func F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIlEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_
func F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw
func F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEcT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEcT_PKc
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IxEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__210__time_put8__do_putEPwRS1_PK2tmcc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__210__time_put8__do_putEPwRS1_PK2tmcc
func F__ZNKSt3__210__time_put8__do_putEPwRS1_PK2tmcc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev
func F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26localeC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC2Ev
func F__ZNSt3__26localeC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct
func F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__222__libcpp_unique_localeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__222__libcpp_unique_localeD2Ev
func F__ZNSt3__222__libcpp_unique_localeD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__210__time_getC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100IPcPNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SC_SB_SB_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__214__scan_keywordB8ne200100IPcPNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SC_SB_SB_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100IPcPNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SC_SB_SB_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIwE9__analyzeEcRKNS_5ctypeIwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218__time_get_storageIwE9__analyzeEcRKNS_5ctypeIwEE
func F__ZNSt3__218__time_get_storageIwE9__analyzeEcRKNS_5ctypeIwEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE
func F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_
func F__ZNSt3__2L10__init_patIcEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F_sha256_sum github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sha256_sum
func F_sha256_sum(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_
func F__ZN9Item_func26val_str_from_val_str_asciiEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_func_regexp_replace18fix_length_and_decEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Item_func_regexp_replace18fix_length_and_decEP3THD
func F__ZN24Item_func_regexp_replace18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Item_func_encode4seedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_func_encode4seedEv
func F__ZN16Item_func_encode4seedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type
func F__ZN23Item_func_dyncol_create15print_argumentsEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String
func F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE
func F__ZN3fmt3v126detail9write_intINS0_14basic_appenderIcEEycEET_S5_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EE(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Item_sum19init_sum_func_checkEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Item_sum19init_sum_func_checkEP3THD
func F__ZN8Item_sum19init_sum_func_checkEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_sum14check_sum_funcEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14check_sum_funcEP3THDPP4Item
func F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_num10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_sum_num10fix_fieldsEP3THDPP4Item
func F__ZN12Item_sum_num10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_sum10add_helperEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Item_sum_sum10add_helperEb
func F__ZN12Item_sum_sum10add_helperEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj
func F__ZNK22Item_func_group_concat14cut_max_lengthEP6Stringjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Item_char_typecast22fix_length_and_dec_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_char_typecast22fix_length_and_dec_strEv
func F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m *base.Module, l0 int32)

//go:linkname F__ZL17extract_date_timeP3THDP19st_date_time_formatPKcjP13st_mysql_time25enum_mysql_timestamp_typePS4_S4_16date_conv_mode_tPK9MY_LOCALEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL17extract_date_timeP3THDP19st_date_time_formatPKcjP13st_mysql_time25enum_mysql_timestamp_typePS4_S4_16date_conv_mode_tPK9MY_LOCALEPK15charset_info_st
func F__ZL17extract_date_timeP3THDP19st_date_time_formatPKcjP13st_mysql_time25enum_mysql_timestamp_typePS4_S4_16date_conv_mode_tPK9MY_LOCALEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN17Item_func_to_date10get_formatEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_func_to_date10get_formatEv
func F__ZN17Item_func_to_date10get_formatEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_
func F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_
func F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_
func F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser7Integer13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser13Fraction_body13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN17Item_xml_str_funcD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_xml_str_funcD2Ev
func F__ZN17Item_xml_str_funcD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL12nodeset2boolP11my_xpath_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL12nodeset2boolP11my_xpath_stP4Item
func F__ZL12nodeset2boolP11my_xpath_stP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22my_xpath_parse_AndExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL22my_xpath_parse_AndExprP11my_xpath_st
func F__ZL22my_xpath_parse_AndExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String
func F__ZL15alloc_tmp_pathsjPP20json_path_with_flagsPP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi
func F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL13append_simpleP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13append_simpleP6StringPKcm
func F__ZL13append_simpleP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8do_mergeP6StringP16st_json_engine_tS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8do_mergeP6StringP16st_json_engine_tS2_
func F__ZL8do_mergeP6StringP16st_json_engine_tS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb
func F__ZL14do_merge_patchP6StringP16st_json_engine_tS2_Pb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String
func F__ZN30Item_func_json_array_intersect28prepare_json_and_create_hashEP16st_json_engine_tP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19handle_nested_valueP16st_json_engine_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19handle_nested_valueP16st_json_engine_t
func F__ZL19handle_nested_valueP16st_json_engine_t(m *base.Module, l0 int32) int32

//go:linkname F__Z26add_schema_interdependenceP3THDP4ListI19Json_schema_keywordES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26add_schema_interdependenceP3THDP4ListI19Json_schema_keywordES4_
func F__Z26add_schema_interdependenceP3THDP4ListI19Json_schema_keywordES4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11is_key_usedP5TABLEjPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11is_key_usedP5TABLEjPK9st_bitmap
func F__Z11is_key_usedP5TABLEjPK9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7key_cmpP16st_key_part_infoPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7key_cmpP16st_key_part_infoPKhj
func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_key_rec_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_key_rec_cmp
func F_key_rec_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23mariadb_error_read_onlyv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23mariadb_error_read_onlyv
func F__Z23mariadb_error_read_onlyv(m *base.Module)

//go:linkname F__Z17mysql_lock_tablesP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17mysql_lock_tablesP3THDPP5TABLEjj
func F__Z17mysql_lock_tablesP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13get_lock_dataP3THDPP5TABLEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13get_lock_dataP3THDPP5TABLEjj
func F__Z13get_lock_dataP3THDPP5TABLEjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD
func F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18check_if_log_tablePK10TABLE_LISTbPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18check_if_log_tablePK10TABLE_LISTbPKc
func F__Z18check_if_log_tablePK10TABLE_LISTbPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache
func F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z13binlog_commitP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13binlog_commitP3THDbb
func F__Z13binlog_commitP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17binlog_cache_data5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17binlog_cache_data5resetEv
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb
func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15binlog_rollbackP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15binlog_rollbackP3THDb
func F__Z15binlog_rollbackP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z25binlog_post_commit_by_xidP5xid_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25binlog_post_commit_by_xidP5xid_t
func F__Z25binlog_post_commit_by_xidP5xid_t(m *base.Module, l0 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG6rotateEbPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG6rotateEbPbb
func F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm
func F__ZN13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN27Binlog_checkpoint_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN27Binlog_checkpoint_log_eventD2Ev
func F__ZN27Binlog_checkpoint_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z21normalize_binlog_namePcPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21normalize_binlog_namePcPKcb
func F__Z21normalize_binlog_namePcPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab
func F__ZN9Event_log32flush_and_set_pending_rows_eventEP3THDP14Rows_log_eventP17binlog_cache_datab(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17general_log_writeP3THD19enum_server_commandPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17general_log_writeP3THD19enum_server_commandPKcm
func F__Z17general_log_writeP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE
func F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b
func F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17binlog_cache_data24init_file_reserved_bytesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17binlog_cache_data24init_file_reserved_bytesEv
func F__ZN17binlog_cache_data24init_file_reserved_bytesEv(m *base.Module, l0 int32) int32

//go:linkname F_compressBound github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compressBound
func F_compressBound(m *base.Module, l0 int32) int32

//go:linkname F__ZN28Format_description_log_event20master_version_splitC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN28Format_description_log_event20master_version_splitC2EPKc
func F__ZN28Format_description_log_event20master_version_splitC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Rows_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Rows_log_eventD2Ev
func F__ZN14Rows_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Table_map_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_map_log_eventD2Ev
func F__ZN19Table_map_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type
func F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_
func F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode
func F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_net_real_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_net_real_write
func F_net_real_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL14net_write_buffP6st_netPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL14net_write_buffP6st_netPKhm
func F__ZL14net_write_buffP6st_netPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_read_packet_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_net_read_packet_reallen
func F_my_net_read_packet_reallen(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN7SEL_ARG19increment_use_countEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG19increment_use_countEl
func F__ZN7SEL_ARG19increment_use_countEl(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb
func F__ZL17ror_intersect_addP18ROR_INTERSECT_INFOP16st_ror_scan_infoP18Json_writer_objectbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcP4Item
func F__ZN18Json_writer_object3addEPKcP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18QUICK_RANGE_SELECT5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18QUICK_RANGE_SELECT5resetEv
func F__ZN18QUICK_RANGE_SELECT5resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN26QUICK_GROUP_MIN_MAX_SELECT11next_prefixEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN26QUICK_GROUP_MIN_MAX_SELECT11next_prefixEv
func F__ZN26QUICK_GROUP_MIN_MAX_SELECT11next_prefixEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN26QUICK_GROUP_MIN_MAX_SELECT12next_min_maxEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN26QUICK_GROUP_MIN_MAX_SELECT12next_min_maxEbb
func F__ZN26QUICK_GROUP_MIN_MAX_SELECT12next_min_maxEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi
func F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field
func F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option
func F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb
func F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root
func F__Z24get_file_options_ulllistRPKcS0_S0_PhP11File_optionP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Protocol10wire_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol10wire_writeEv
func F__ZN8Protocol10wire_writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st
func F__ZN8Protocol20store_string_or_nullEPKcPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN15Protocol_binary14store_datetimeEP13st_mysql_timei github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Protocol_binary14store_datetimeEP13st_mysql_timei
func F__ZN15Protocol_binary14store_datetimeEP13st_mysql_timei(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcbbx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20throw_bounds_warningP3THDPKcbbx
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver
func F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17append_json_pointP6StringjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17append_json_pointP6StringjPKc
func F__ZL17append_json_pointP6StringjPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64)

//go:linkname F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi
func F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) float64

//go:linkname F__ZN15start_new_transD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15start_new_transD2Ev
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNK10Sp_handler15sp_find_routineEP3THDPK23Database_qualified_nameb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10Sp_handler15sp_find_routineEP3THDPK23Database_qualified_nameb
func F__ZNK10Sp_handler15sp_find_routineEP3THDPK23Database_qualified_nameb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST
func F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb
func F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item
func F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root
func F__ZN7sp_head6createEP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_pathP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZN7sp_head14set_body_startEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head14set_body_startEP3THDPKc
func F__ZN7sp_head14set_body_startEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head9reset_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head9reset_lexEP3THD
func F__ZN7sp_head9reset_lexEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta
func F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj
func F__ZN7sp_head14add_instr_jumpEP3THDP11sp_pcontextj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE
func F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb
func F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition
func F__ZNK22Qualified_column_ident16resolve_type_refEP3THDP17Column_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm
func F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11sp_rcontext12set_variableEP3THDjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11sp_rcontext12set_variableEP3THDjPP4Item
func F__ZN11sp_rcontext12set_variableEP3THDjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item
func F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item
func F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item
func F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9sp_cursor7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9sp_cursor7destroyEv
func F__ZN9sp_cursor7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16get_current_userP3THDP8LEX_USERb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16get_current_userP3THDP8LEX_USERb
func F__Z16get_current_userP3THDP8LEX_USERb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE
func F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18close_thread_tableP3THDPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18close_thread_tableP3THDPP5TABLE
func F__Z18close_thread_tableP3THDPP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z29close_thread_tables_for_queryP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29close_thread_tables_for_queryP3THD
func F__Z29close_thread_tables_for_queryP3THD(m *base.Module, l0 int32)

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD
func F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE
func F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej
func F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11lock_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11lock_tablesP3THDP10TABLE_LISTjj
func F__Z11lock_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj
func F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23find_field_in_table_refP3THDP10TABLE_LISTRK16Lex_ident_columnPKcS7_S7_P4ListIS1_EPP4ItembbPtbPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23find_field_in_table_refP3THDP10TABLE_LISTRK16Lex_ident_columnPKcS7_S7_P4ListIS1_EPP4ItembbPtbPS2_
func F__Z23find_field_in_table_refP3THDP10TABLE_LISTRK16Lex_ident_columnPKcS7_S7_P4ListIS1_EPP4ItembbPtbPS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18close_mysql_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18close_mysql_tablesP3THD
func F__Z18close_mysql_tablesP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE24open_hlindexes_for_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE24open_hlindexes_for_writeEv
func F__ZN5TABLE24open_hlindexes_for_writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE16unlock_hlindexesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE16unlock_hlindexesEv
func F__ZN5TABLE16unlock_hlindexesEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache16lock_and_suspendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache16lock_and_suspendEv
func F__ZN11Query_cache16lock_and_suspendEv(m *base.Module)

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj
func F__ZN11Query_cache6insertEP3THDP15Query_cache_tlsPKcmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache5abortEP3THDP15Query_cache_tls github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Query_cache5abortEP3THDP15Query_cache_tls
func F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache14allocate_blockEmcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache14allocate_blockEmcm
func F__ZN11Query_cache14allocate_blockEmcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache10invalidateEP3THDP5TABLEc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache10invalidateEP3THDP5TABLEc
func F__ZN11Query_cache10invalidateEP3THDP5TABLEc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_subselect14get_identifierEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_in_subselect14get_identifierEv
func F__ZN17Item_in_subselect14get_identifierEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN
func F__ZN17Item_in_subselect26select_in_like_transformerEP4JOIN(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result
func F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_thd_ddl_options github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_ddl_options
func F_thd_ddl_options(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THDC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THDC2Eybb
func F__ZN3THDC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD15raise_conditionEPK13Sql_condition github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD15raise_conditionEPK13Sql_condition
func F__ZN3THD15raise_conditionEPK13Sql_condition(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thd_calloc
func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_memdup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_thd_memdup
func F_thd_memdup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX
func F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena10free_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_arena10free_itemsEv
func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm
func F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb
func F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD23make_explain_field_listER4ListI4ItemEhb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD23make_explain_field_listER4ListI4ItemEhb
func F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj
func F__ZN11select_send24send_result_set_metadataER4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Statement22set_n_backup_statementEPS_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Statement22set_n_backup_statementEPS_S0_
func F__ZN9Statement22set_n_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Statement24restore_backup_statementEPS_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Statement24restore_backup_statementEPS_S0_
func F__ZN9Statement24restore_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_
func F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK16Security_context17priv_user_matchesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Security_context17priv_user_matchesEPKS_
func F__ZNK16Security_context17priv_user_matchesEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_
func F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_thd_wait_end
func F_thd_wait_end(m *base.Module, l0 int32)

//go:linkname F_print_check_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_print_check_msg
func F_print_check_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN3THD41commit_whole_transaction_and_close_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD41commit_whole_transaction_and_close_tablesEv
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15start_new_transC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15start_new_transC2EP3THD
func F__ZN15start_new_transC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t
func F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24get_default_db_collationP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24get_default_db_collationP3THDPKc
func F__Z24get_default_db_collationP3THDPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Sql_condition19copy_opt_attributesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Sql_condition19copy_opt_attributesEPKS_
func F__ZN13Sql_condition19copy_opt_attributesEPKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Sql_condition24set_builtin_message_textEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Sql_condition24set_builtin_message_textEPKc
func F__ZN13Sql_condition24set_builtin_message_textEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Sql_condition15assign_defaultsEP3THDPK15Sql_state_errno github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Sql_condition15assign_defaultsEP3THDPK15Sql_state_errno
func F__ZN13Sql_condition15assign_defaultsEP3THDPK15Sql_state_errno(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20mysql_ha_close_tableP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20mysql_ha_close_tableP11SQL_HANDLER
func F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m *base.Module, l0 int32)

//go:linkname F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string
func F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b
func F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST
func F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST
func F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27mysql_insert_select_prepareP3THDP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27mysql_insert_select_prepareP3THDP13select_result
func F__Z27mysql_insert_select_prepareP3THDP13select_result(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13select_insert11prepare_eofEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13select_insert11prepare_eofEb
func F__ZN13select_insert11prepare_eofEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD11parse_errorEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11parse_errorEjPKc
func F__ZN3THD11parse_errorEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX16main_select_pushEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16main_select_pushEb
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEXC2Ev
func F__ZN3LEXC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX5startEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX5startEP3THD
func F__ZN3LEX5startEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX
func F__Z26init_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX
func F__Z25end_lex_with_single_tableP3THDP5TABLEP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string
func F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident
func F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list
func F__ZN3LEX32restore_backup_query_tables_listEP17Query_tables_list(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex16set_explain_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex16set_explain_typeEb
func F__ZN13st_select_lex16set_explain_typeEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query
func F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX10alloc_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX10alloc_unitEv
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX12alloc_selectEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX12alloc_selectEb
func F__ZN3LEX12alloc_selectEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit
func F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX12push_contextEP23Name_resolution_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12push_contextEP23Name_resolution_context
func F__ZN3LEX12push_contextEP23Name_resolution_context(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string
func F__ZNK3LEX31is_trigger_new_or_old_referenceEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st
func F__ZN3LEX21sp_for_loop_incrementEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st
func F__ZN3LEX26sp_for_loop_cursor_iterateEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb
func F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX22sp_while_loop_finalizeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX22sp_while_loop_finalizeEP3THD
func F__ZN3LEX22sp_while_loop_finalizeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb
func F__ZN3LEX34create_and_link_Item_trigger_fieldEP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX20call_statement_startEP3THDP7sp_name
func F__ZN3LEX20call_statement_startEP3THDP7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE
func F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb
func F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN3LEX18set_field_type_udtEP17Lex_field_type_stRK25st_mysql_const_lex_stringRK21Lex_length_and_dec_stRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_process_optimizer_costs github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_process_optimizer_costs
func F_process_optimizer_costs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_
func F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi
func F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_
func F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs
func F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi
func F__Z23prepare_select_for_nameP3THDPKcmP5TABLEP5FieldPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL34initialize_tables_for_help_commandP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL34initialize_tables_for_help_commandP3THDP10TABLE_LIST
func F__ZL34initialize_tables_for_help_commandP3THDP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__ZL27init_items_for_help_commandILm4ELm12EEbP3THDP13st_select_lexRAT__10TABLE_LISTRAT0__13st_find_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL27init_items_for_help_commandILm4ELm12EEbP3THDP13st_select_lexRAT__10TABLE_LISTRAT0__13st_find_field
func F__ZL27init_items_for_help_commandILm4ELm12EEbP3THDP13st_select_lexRAT__10TABLE_LISTRAT0__13st_find_field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb
func F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20fill_answer_1_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20fill_answer_1_fieldsP3THDP4ListI4ItemE
func F__ZL20fill_answer_1_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32fill_check_table_metadata_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z32fill_check_table_metadata_fieldsP3THDP4ListI4ItemE
func F__Z32fill_check_table_metadata_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19open_only_one_tableP3THDP10TABLE_LISTbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19open_only_one_tableP3THDP10TABLE_LISTbb
func F__ZL19open_only_one_tableP3THDP10TABLE_LISTbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL22send_read_only_warningP3THDPK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL22send_read_only_warningP3THDPK25st_mysql_const_lex_stringS3_
func F__ZL22send_read_only_warningP3THDPK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL20admin_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL20admin_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob
func F__ZL20admin_recreate_tableP3THDP10TABLE_LISTP13Recreate_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc
func F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z30run_set_statement_if_requestedP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z30run_set_statement_if_requestedP3THDP3LEX
func F__Z30run_set_statement_if_requestedP3THDP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15insert_precheckP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15insert_precheckP3THDP10TABLE_LIST
func F__Z15insert_precheckP3THDP10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__Z18check_ident_lengthPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18check_ident_lengthPK25st_mysql_const_lex_string
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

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

//go:linkname F__Z21create_table_precheckP3THDP10TABLE_LISTS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_table_precheckP3THDP10TABLE_LISTS2_
func F__Z21create_table_precheckP3THDP10TABLE_LISTS2_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19get_default_definerP3THDP8LEX_USERb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19get_default_definerP3THDP8LEX_USERb
func F__Z19get_default_definerP3THDP8LEX_USERb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15part_type_errorP3THDP14partition_infoPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15part_type_errorP3THDP14partition_infoPKcS2_
func F__Z15part_type_errorP3THDP14partition_infoPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range
func F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z14set_part_stateP10Alter_infoP14partition_info15partition_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14set_part_stateP10Alter_infoP14partition_info15partition_state
func F__Z14set_part_stateP10Alter_infoP14partition_info15partition_state(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum
func F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list
func F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi
func F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12reap_pluginsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL12reap_pluginsv
func F__ZL12reap_pluginsv(m *base.Module)

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZNK17sys_var_pluginvar12do_value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9StatementC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9StatementC2Ev
func F__ZN9StatementC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL24mysql_test_insert_commonP18Prepared_statementP10TABLE_LISTR4ListI4ItemERS3_IS5_ES6_S6_15enum_duplicatesb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL24mysql_test_insert_commonP18Prepared_statementP10TABLE_LISTR4ListI4ItemERS3_IS5_ES6_S6_15enum_duplicatesb
func F__ZL24mysql_test_insert_commonP18Prepared_statementP10TABLE_LISTR4ListI4ItemERS3_IS5_ES6_S6_15enum_duplicatesb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL14send_prep_stmtP18Prepared_statementj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL14send_prep_stmtP18Prepared_statementj
func F__ZL14send_prep_stmtP18Prepared_statementj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler
func F__ZL30mysql_test_show_create_routineP18Prepared_statementPK10Sp_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL32mysql_sql_stmt_execute_immediateP3THDbP13select_resultPP18Server_side_cursorRK10InstrSlice github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL32mysql_sql_stmt_execute_immediateP3THDbP13select_resultPP18Server_side_cursorRK10InstrSlice
func F__ZL32mysql_sql_stmt_execute_immediateP3THDbP13select_resultPP18Server_side_cursorRK10InstrSlice(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18Prepared_statementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statementD2Ev
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAMD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20TRIGGER_RENAME_PARAMD2Ev
func F__ZN20TRIGGER_RENAME_PARAMD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex
func F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__ZN4JOIN6reinitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN6reinitEv
func F__ZN4JOIN6reinitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit
func F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN4JOIN13build_explainEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4JOIN13build_explainEv
func F__ZN4JOIN13build_explainEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN14optimize_innerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4JOIN14optimize_innerEv
func F__ZN4JOIN14optimize_innerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN15optimize_stage2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN15optimize_stage2Ev
func F__ZN4JOIN15optimize_stage2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z21join_init_read_recordP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21join_init_read_recordP13st_join_table
func F__Z21join_init_read_recordP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4JOIN19shrink_join_buffersEP13st_join_tableyy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4JOIN19shrink_join_buffersEP13st_join_tableyy
func F__ZN4JOIN19shrink_join_buffersEP13st_join_tableyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN4JOIN4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN4execEv
func F__ZN4JOIN4execEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj
func F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_
func F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32)

//go:linkname F__ZN13st_join_table22calc_used_field_lengthEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table22calc_used_field_lengthEb
func F__ZN13st_join_table22calc_used_field_lengthEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN12Item_func_eq14check_equalityEP3THDP10COND_EQUALP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_func_eq14check_equalityEP3THDP10COND_EQUALP4ListI4ItemE
func F__ZN12Item_func_eq14check_equalityEP3THDP10COND_EQUALP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_
func F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler
func F__ZN17Item_result_field32create_tmp_field_ex_from_handlerEP11st_mem_rootP5TABLEP13Tmp_field_srcPK15Tmp_field_paramPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL20test_if_quick_selectP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20test_if_quick_selectP13st_join_table
func F__ZL20test_if_quick_selectP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref
func F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String
func F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String
func F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE
func F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z29get_quote_char_for_identifierP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29get_quote_char_for_identifierP3THDPKcm
func F__Z29get_quote_char_for_identifierP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb
func F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb
func F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15add_status_varsP17st_mysql_show_var github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15add_status_varsP17st_mysql_show_var
func F__Z15add_status_varsP17st_mysql_show_var(m *base.Module, l0 int32) int32

//go:linkname F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST
func F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j
func F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item
func F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj
func F__ZL30store_schema_partitions_recordP3THDP5TABLES2_P17partition_elementP7handlerj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String
func F__ZL32get_partition_column_descriptionP3THDP14partition_infoP10p_elem_valR6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE
func F__ZL26store_schema_period_recordP3THDP10TABLE_LISTP5TABLEPK25st_mysql_const_lex_stringS7_RKN11TABLE_SHARE13period_info_tE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_thd_get_error_context_description github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_get_error_context_description
func F_thd_get_error_context_description(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19TABLE_STATISTICS_CBD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19TABLE_STATISTICS_CBD2Ev
func F__ZN19TABLE_STATISTICS_CBD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z25free_statistics_for_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25free_statistics_for_tableP5TABLE
func F__Z25free_statistics_for_tableP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZL16open_stat_tablesP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16open_stat_tablesP3THDP10TABLE_LISTb
func F__ZL16open_stat_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Stat_table11update_statEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Stat_table11update_statEv
func F__ZN10Stat_table11update_statEv(m *base.Module, l0 int32) int32

//go:linkname F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST
func F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_
func F__Z27rename_table_in_stat_tablesP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN13Binary_string10real_allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string10real_allocEm
func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string11realloc_rawEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string11realloc_rawEm
func F__ZN13Binary_string11realloc_rawEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String7set_intExbPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String7set_intExbPK15charset_info_st
func F__ZN6String7set_intExbPK15charset_info_st(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7set_hexEy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string7set_hexEy
func F__ZN13Binary_string7set_hexEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj
func F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN13Binary_string4copyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string4copyEv
func F__ZN13Binary_string4copyEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Binary_string4copyERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Binary_string4copyERKS_
func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string4copyEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Binary_string4copyEPKcm
func F__ZN13Binary_string4copyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj
func F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st
func F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string18realloc_with_extraEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string18realloc_with_extraEm
func F__ZN13Binary_string18realloc_with_extraEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string15append_longlongEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string15append_longlongEx
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string6shrinkEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string6shrinkEm
func F__ZN13Binary_string6shrinkEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string7replaceEjjPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string7replaceEjjPKcj
func F__ZN13Binary_string7replaceEjjPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st
func F__ZN6String35append_for_single_quote_using_mb_wcEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z23error_if_mysql50_prefixPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23error_if_mysql50_prefixPKcj
func F__Z23error_if_mysql50_prefixPKcj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21tablename_to_filenamePKcPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21tablename_to_filenamePKcPcm
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc
func F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j
func F__Z31build_lower_case_table_filenamePcmPK25st_mysql_const_lex_stringS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb
func F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc
func F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc
func F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj
func F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE
func F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14ddl_log_revertP3THDP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ddl_log_revertP3THDP16st_ddl_log_state
func F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20ddl_log_update_phaseP16st_ddl_log_stateh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20ddl_log_update_phaseP16st_ddl_log_stateh
func F__Z20ddl_log_update_phaseP16st_ddl_log_stateh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21ddl_log_disable_entryP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21ddl_log_disable_entryP16st_ddl_log_state
func F__Z21ddl_log_disable_entryP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z18ddl_log_update_xidP16st_ddl_log_statey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18ddl_log_update_xidP16st_ddl_log_statey
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z20ddl_log_rename_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20ddl_log_rename_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_S5_
func F__Z20ddl_log_rename_tableP16st_ddl_log_stateP10handlertonPK25st_mysql_const_lex_stringS5_S5_S5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry
func F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_
func F__ZL12ddl_log_dropP16st_ddl_log_state19ddl_log_action_codejP10handlertonPK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_
func F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAM5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20TRIGGER_RENAME_PARAM5resetEv
func F__ZN20TRIGGER_RENAME_PARAM5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_listD2Ev
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_
func F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state
func F__ZN19Table_triggers_list12drop_triggerEP3THDP10TABLE_LISTP25st_mysql_const_lex_stringP6StringP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb
func F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc
func F__ZL21build_trig_stmt_queryP3THDP10TABLE_LISTP6StringS4_P25st_mysql_const_lex_stringPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger
func F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_
func F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_
func F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty
func F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18st_select_lex_unit8optimizeEv
func F__ZN18st_select_lex_unit8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD
func F__ZN14Sql_cmd_update42processing_as_multitable_update_prohibitedEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z10view_checkP3THDP10TABLE_LISTP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10view_checkP3THDP10TABLE_LISTP15st_ha_check_opt
func F__Z10view_checkP3THDP10TABLE_LISTP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_
func F__Z17mysql_rename_viewP3THDPK25st_mysql_const_lex_stringS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN21Gcalc_result_receiver9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Gcalc_result_receiver9add_pointEdd
func F__ZN21Gcalc_result_receiver9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN21Gcalc_result_receiver14complete_shapeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Gcalc_result_receiver14complete_shapeEv
func F__ZN21Gcalc_result_receiver14complete_shapeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Gcalc_result_receiver12single_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Gcalc_result_receiver12single_pointEdd
func F__ZN21Gcalc_result_receiver12single_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN10Gcalc_heap14new_point_infoEddj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Gcalc_heap14new_point_infoEddj
func F__ZN10Gcalc_heap14new_point_infoEddj(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32

//go:linkname F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb
func F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64

//go:linkname F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj
func F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc
func F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc
func F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b
func F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z14open_table_defP3THDP11TABLE_SHAREj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14open_table_defP3THDP11TABLE_SHAREj
func F__Z14open_table_defP3THDP11TABLE_SHAREj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m
func F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE
func F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm
func F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5TABLE31update_engine_independent_statsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE31update_engine_independent_statsEv
func F__ZN5TABLE31update_engine_independent_statsEv(m *base.Module, l0 int32)

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZNK5TABLE14fill_item_listEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5TABLE14fill_item_listEP4ListI4ItemE
func F__ZNK5TABLE14fill_item_listEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string
func F__Z17create_view_fieldP3THDP10TABLE_LISTPP4ItemP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST
func F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN24Field_iterator_table_ref4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Field_iterator_table_ref4nextEv
func F__ZN24Field_iterator_table_ref4nextEv(m *base.Module, l0 int32)

//go:linkname F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb
func F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5TABLE18mark_index_columnsEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE18mark_index_columnsEjP9st_bitmap
func F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE10alloc_keysEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE10alloc_keysEj
func F__ZN5TABLE10alloc_keysEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b
func F__ZN5TABLE11add_tmp_keyEjjPFjPhES0_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST17reset_const_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST17reset_const_tableEv
func F__ZN10TABLE_LIST17reset_const_tableEv(m *base.Module, l0 int32)

//go:linkname F__ZN8TR_tableC2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableC2EP3THDb
func F__ZN8TR_tableC2EP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8TR_tableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableD2Ev
func F__ZN8TR_tableD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN8TR_table5queryEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8TR_table5queryEy
func F__ZN8TR_table5queryEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string
func F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal23str_to_datetime_or_dateEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t
func F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32)

//go:linkname F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t
func F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb
func F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN6UniqueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6UniqueD2Ev
func F__ZN6UniqueD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_
func F__ZN6Unique4walkEP5TABLEPFiPvjS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL15pack_expressionP6StringP19Virtual_column_infoj19enum_vcol_info_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL15pack_expressionP6StringP19Virtual_column_infoj19enum_vcol_info_type
func F__ZL15pack_expressionP6StringP19Virtual_column_infoj19enum_vcol_info_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info9get_cloneEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info9get_cloneEP3THDb
func F__ZN14partition_info9get_cloneEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj
func F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info16check_engine_mixEP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14partition_info16check_engine_mixEP10handlertonb
func F__ZN14partition_info16check_engine_mixEP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_
func F__ZN14partition_info20check_partition_infoEP3THDPP10handlertonP7handlerP14HA_CREATE_INFOPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14partition_info15fix_parser_dataEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info15fix_parser_dataEP3THD
func F__ZN14partition_info15fix_parser_dataEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj
func F__ZN14partition_info26fix_column_value_functionsEP3THDP10p_elem_valj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK14partition_info24error_if_requires_valuesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK14partition_info24error_if_requires_valuesEv
func F__ZNK14partition_info24error_if_requires_valuesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition
func F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26is_set_timestamp_forbiddenP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26is_set_timestamp_forbiddenP3THD
func F__Z26is_set_timestamp_forbiddenP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t
func F__ZNK17Sys_var_vers_asof9value_ptrEP3THDR21vers_asof_timestamp_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11FVectorNode16load_from_recordEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11FVectorNode16load_from_recordEP5TABLE
func F__ZN11FVectorNode16load_from_recordEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23mhnsw_hlindex_table_defP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23mhnsw_hlindex_table_defP3THDj
func F__Z23mhnsw_hlindex_table_defP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IbEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IPKvEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IPKvEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IPKvEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z12ut_print_bufP8_IO_FILEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12ut_print_bufP8_IO_FILEPKvm
func F__Z12ut_print_bufP8_IO_FILEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN2ib5fatalD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib5fatalD2Ev
func F__ZN2ib5fatalD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib14fatal_or_errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib14fatal_or_errorD2Ev
func F__ZN2ib14fatal_or_errorD2Ev(m *base.Module, l0 int32)

//go:linkname F_tpool_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_tpool_wait_begin
func F_tpool_wait_begin(m *base.Module)

//go:linkname F_tpool_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_tpool_wait_end
func F_tpool_wait_end(m *base.Module)

//go:linkname F__ZN5tpool10task_groupD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool10task_groupD2Ev
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool13waitable_task4waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5tpool13waitable_task4waitEv
func F__ZN5tpool13waitable_task4waitEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadC2IMN5tpool19thread_pool_genericEFvPNS2_11worker_dataEEJPS3_RS5_ETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSB_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadC2IMN5tpool19thread_pool_genericEFvPNS2_11worker_dataEEJPS3_RS5_ETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSB_DpOT0_
func F__ZNSt3__26threadC2IMN5tpool19thread_pool_genericEFvPNS2_11worker_dataEEJPS3_RS5_ETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSB_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16ib_vector_resizeP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16ib_vector_resizeP11ib_vector_t
func F__Z16ib_vector_resizeP11ib_vector_t(m *base.Module, l0 int32)

//go:linkname F__ZN14srw_mutex_implILb1EE13wait_and_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14srw_mutex_implILb1EE13wait_and_lockEv
func F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m *base.Module, l0 int32)

//go:linkname F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv
func F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7rd_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9srw_lock_ILb1EE7rd_waitEv
func F__ZN9srw_lock_ILb1EE7rd_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9srw_lock_ILb1EE7wr_waitEv
func F__ZN9srw_lock_ILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile14open_read_onlyEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Datafile14open_read_onlyEb
func F__ZN8Datafile14open_read_onlyEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile12set_filepathEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Datafile12set_filepathEPKc
func F__ZN8Datafile12set_filepathEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Datafile21read_first_page_flagsEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Datafile21read_first_page_flagsEPKh
func F__ZN8Datafile21read_first_page_flagsEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile15read_first_pageEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile15read_first_pageEb
func F__ZN8Datafile15read_first_pageEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile21validate_for_recoveryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Datafile21validate_for_recoveryEv
func F__ZN8Datafile21validate_for_recoveryEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE
func F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL20lock_prdt_consistentP9lock_prdtS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20lock_prdt_consistentP9lock_prdtS0_m
func F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8eval_cmpP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8eval_cmpP11func_node_t
func F__Z8eval_cmpP11func_node_t(m *base.Module, l0 int32) int32

//go:linkname F__Z9eval_funcP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z9eval_funcP11func_node_t
func F__Z9eval_funcP11func_node_t(m *base.Module, l0 int32)

//go:linkname F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv
func F__Z17opt_find_all_colsmP12dict_index_tP12ut_list_baseI10sym_node_tMS2_12ut_list_nodeIS2_EEP6plan_tPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm
func F__ZL31opt_check_exp_determined_beforePvP10sel_node_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19buf_buddy_alloc_lowmPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19buf_buddy_alloc_lowmPb
func F__Z19buf_buddy_alloc_lowmPb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_page_t9read_waitEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_page_t9read_waitEP5trx_t
func F__ZN10buf_page_t9read_waitEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21buf_read_ahead_random9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21buf_read_ahead_random9page_id_t
func F__Z21buf_read_ahead_random9page_id_t(m *base.Module, l0 int64)

//go:linkname F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD
func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL22buf_read_release_countP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL22buf_read_release_countP11buf_block_tm
func F__ZL22buf_read_release_countP11buf_block_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb
func F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12dtuple_printP8_IO_FILEPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12dtuple_printP8_IO_FILEPK8dtuple_t
func F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm
func F__Z22dtuple_convert_big_recP12dict_index_tP5upd_tP8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t
func F__Z27dtuple_convert_back_big_recP12dict_index_tP8dtuple_tP9big_rec_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14init_crypt_keyP12crypt_info_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL14init_crypt_keyP12crypt_info_tb
func F__ZL14init_crypt_keyP12crypt_info_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16srv_mon_get_info12monitor_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16srv_mon_get_info12monitor_id_t
func F__Z16srv_mon_get_info12monitor_id_t(m *base.Module, l0 int32) int32

//go:linkname F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t
func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI6recalcLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZL21fil_page_compress_lowPKhPhmmj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21fil_page_compress_lowPKhPhmmj
func F__ZL21fil_page_compress_lowPKhPhmmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc
func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t10drop_tableERK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t10drop_tableERK12dict_table_t
func F__ZN5trx_t10drop_tableERK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm
func F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t
func F__ZL25row_mysql_get_table_errorP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25row_mysql_delay_if_neededv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25row_mysql_delay_if_neededv
func F__ZL25row_mysql_delay_if_neededv(m *base.Module)

//go:linkname F__ZL23init_fts_doc_id_for_refP12dict_table_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23init_fts_doc_id_for_refP12dict_table_tPm
func F__ZL23init_fts_doc_id_for_refP12dict_table_tPm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t
func F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t
func F__Z24rtr_index_build_node_ptrPK12dict_index_tPK7rtr_mbrPKhmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_
func F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14mem_heap_emptyP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14mem_heap_emptyP16mem_block_info_t
func F__ZL14mem_heap_emptyP16mem_block_info_t(m *base.Module, l0 int32)

//go:linkname F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t
func F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t
func F__ZL20row_ins_set_detailedP5trx_tP14dict_foreign_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25row_ins_foreign_trx_printP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL25row_ins_foreign_trx_printP5trx_t
func F__ZL25row_ins_foreign_trx_printP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t
func F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc
func F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st
func F__ZL23fts_optimize_fetch_nodeP10sel_node_tP11fts_fetch_tP11ib_vector_tRK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z19fts_sync_during_ddlP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19fts_sync_during_ddlP12dict_table_t
func F__Z19fts_sync_during_ddlP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb
func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fts_lock_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15fts_lock_tablesP5trx_tRK12dict_table_t
func F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb
func F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty
func F__Z23fts_create_index_tablesP5trx_tPK12dict_index_ty(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state
func F__Z14fts_trx_add_opP5trx_tP12dict_table_ty13fts_row_state(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t
func F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t
func F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8PageBulk4initEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8PageBulk4initEj
func F__ZN8PageBulk4initEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8PageBulk6commitEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8PageBulk6commitEb
func F__ZN8PageBulk6commitEb(m *base.Module, l0 int32)

//go:linkname F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv
func F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m *base.Module, l0 int32)

//go:linkname F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv
func F__ZN8PageBulk10finishPageILNS_6formatE0EEEvv(m *base.Module, l0 int32)

//go:linkname F__ZN8PageBulk6copyInEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8PageBulk6copyInEPh
func F__ZN8PageBulk6copyInEPh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt
func F__ZN8PageBulk10insertPageILNS_6formatE1EEEvPhPt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b
func F__ZN7BtrBulk10pageCommitEP8PageBulkS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8PageBulkD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8PageBulkD2Ev
func F__ZN8PageBulkD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZN7BtrBulk7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7BtrBulk7releaseEv
func F__ZN7BtrBulk7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN7BtrBulk5latchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7BtrBulk5latchEv
func F__ZN7BtrBulk5latchEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE2EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t
func F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_
func F__Z22row_merge_drop_indexesP5trx_tP12dict_table_tbPKS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL26row_merge_file_create_modePKci github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26row_merge_file_create_modePKci
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32

//go:linkname F__Z22row_merge_file_destroyP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22row_merge_file_destroyP12merge_file_t
func F__Z22row_merge_file_destroyP12merge_file_t(m *base.Module, l0 int32)

//go:linkname F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t
func F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16row_merge_bulk_tC2EP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16row_merge_bulk_tC2EP12dict_table_tb
func F__ZN16row_merge_bulk_tC2EP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t
func F__ZN16row_merge_bulk_t20bulk_insert_bufferedERK8dtuple_tRK12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy
func F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN9srw_lock_ILb1EE7wr_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9srw_lock_ILb1EE7wr_lockEv
func F__ZN9srw_lock_ILb1EE7wr_lockEv(m *base.Module, l0 int32)

//go:linkname F__ZL21btr_node_ptr_max_sizePK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21btr_node_ptr_max_sizePK12dict_index_t
func F__ZL21btr_node_ptr_max_sizePK12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t
func F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN5mtr_t18index_lock_upgradeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t18index_lock_upgradeEv
func F__ZN5mtr_t18index_lock_upgradeEv(m *base.Module, l0 int32)

//go:linkname F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t
func F__ZL24btr_cur_will_modify_treeP12dict_index_tPKh15btr_intention_tS2_mmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t
func F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t
func F__ZL25btr_cur_prefetch_siblingsPK11buf_block_tPK12dict_index_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t
func F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t
func F__Z23btr_cur_update_in_placemP9btr_cur_tPtPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL27btr_cur_trim_alter_metadataP8dtuple_tPK12dict_index_tPK5upd_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27btr_cur_trim_alter_metadataP8dtuple_tPK12dict_index_tPK5upd_tP5trx_t
func F__ZL27btr_cur_trim_alter_metadataP8dtuple_tPK12dict_index_tPK5upd_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t
func F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op
func F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj
func F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t
func F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t
func F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17row_build_row_refmP12dict_index_tPKhP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17row_build_row_refmP12dict_index_tPKhP16mem_block_info_t
func F__Z17row_build_row_refmP12dict_index_tPKhP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t
func F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t
func F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t
func F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t
func F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm
func F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z12row_upd_stepP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12row_upd_stepP9que_thr_t
func F__Z12row_upd_stepP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10upd_node_t16vers_make_deleteEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10upd_node_t16vers_make_deleteEP5trx_t
func F__ZN10upd_node_t16vers_make_deleteEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14yy_fatal_errorPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14yy_fatal_errorPKc
func F__ZL14yy_fatal_errorPKc(m *base.Module, l0 int32)

//go:linkname F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t
func F__Z21pars_select_statementP10sel_node_tP10sym_node_tPvP15pars_res_word_tS5_P12order_node_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL24pars_resolve_exp_columnsP10sym_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24pars_resolve_exp_columnsP10sym_node_tPv
func F__ZL24pars_resolve_exp_columnsP10sym_node_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL23pars_retrieve_table_defP10sym_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL23pars_retrieve_table_defP10sym_node_t
func F__ZL23pars_retrieve_table_defP10sym_node_t(m *base.Module, l0 int32)

//go:linkname F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z26pars_info_add_int4_literalP11pars_info_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26pars_info_add_int4_literalP11pars_info_tPKcm
func F__Z26pars_info_add_int4_literalP11pars_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25pars_info_add_ull_literalP11pars_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25pars_info_add_ull_literalP11pars_info_tPKcy
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv
func F__ZN12_GLOBAL__N_115IndexLevelStats13analyze_levelEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12_GLOBAL__N_19PageStats4scanEPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12_GLOBAL__N_19PageStats4scanEPKhb
func F__ZN12_GLOBAL__N_19PageStats4scanEPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8ReadView4openEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8ReadView4openEP5trx_t
func F__ZN8ReadView4openEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase
func F__ZNK9trx_sys_t17clone_oldest_viewEP12ReadViewBase(m *base.Module)

//go:linkname F__Z15my_error_innodb7dberr_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15my_error_innodb7dberr_tPKcm
func F__Z15my_error_innodb7dberr_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL23innobase_table_is_emptyP14row_prebuilt_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23innobase_table_is_emptyP14row_prebuilt_tb
func F__ZL23innobase_table_is_emptyP14row_prebuilt_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29instant_alter_column_possibleRK12dict_table_tPK18Alter_inplace_infoPK22ha_table_option_structPK5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL29instant_alter_column_possibleRK12dict_table_tPK18Alter_inplace_infoPK22ha_table_option_structPK5TABLEb
func F__ZL29instant_alter_column_possibleRK12dict_table_tPK18Alter_inplace_infoPK22ha_table_option_structPK5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b
func F__ZL29innobase_fts_check_doc_id_colPK12dict_table_tPK5TABLEPmS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm
func F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL14mem_heap_allocP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14mem_heap_allocP16mem_block_info_tm
func F__ZL14mem_heap_allocP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25online_retry_drop_indexesP12dict_table_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25online_retry_drop_indexesP12dict_table_tP3THD
func F__ZL25online_retry_drop_indexesP12dict_table_tP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN23ha_innobase_inplace_ctxC2ERP14row_prebuilt_tPP12dict_index_tmPP14dict_foreign_tmS8_mbP16mem_block_info_tP12dict_table_tPPKcmyybby github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN23ha_innobase_inplace_ctxC2ERP14row_prebuilt_tPP12dict_index_tmPP14dict_foreign_tmS8_mbP16mem_block_info_tP12dict_table_tPPKcmyybby
func F__ZN23ha_innobase_inplace_ctxC2ERP14row_prebuilt_tPP12dict_index_tmPP14dict_foreign_tmS8_mbP16mem_block_info_tP12dict_table_tPPKcmyybby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int64, l14 int64, l15 int32, l16 int32, l17 int64)

//go:linkname F__ZL28prepare_inplace_drop_virtualP18Alter_inplace_infoPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28prepare_inplace_drop_virtualP18Alter_inplace_infoPK5TABLE
func F__ZL28prepare_inplace_drop_virtualP18Alter_inplace_infoPK5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27prepare_inplace_add_virtualP18Alter_inplace_infoPK5TABLES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27prepare_inplace_add_virtualP18Alter_inplace_infoPK5TABLES3_
func F__ZL27prepare_inplace_add_virtualP18Alter_inplace_infoPK5TABLES3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24commit_unlock_and_unlinkP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24commit_unlock_and_unlinkP5trx_t
func F__ZL24commit_unlock_and_unlinkP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE
func F__ZL25innobase_find_equiv_indexPKPKcjPK6st_keyN3st_4spanIjEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17create_index_dictP5trx_tP12dict_index_t16fil_encryption_tjPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17create_index_dictP5trx_tP12dict_index_t16fil_encryption_tjPK16dict_add_v_col_t
func F__ZL17create_index_dictP5trx_tP12dict_index_t16fil_encryption_tjPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12dict_index_t16assign_new_v_colEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12dict_index_t16assign_new_v_colEm
func F__ZN12dict_index_t16assign_new_v_colEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__ZL25innobase_create_index_defPK5TABLEPK6st_keymbbP11index_def_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL25innobase_create_index_defPK5TABLEPK6st_keymbbP11index_def_tP16mem_block_info_t
func F__ZL25innobase_create_index_defPK5TABLEPK6st_keymbbP11index_def_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_Lb0EEEvT1_SE_T0_NS_15iterator_traitsISE_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_Lb0EEEvT1_SE_T0_NS_15iterator_traitsISE_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_Lb0EEEvT1_SE_T0_NS_15iterator_traitsISE_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t
func F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23page_cur_insert_rec_zipP10page_cur_tPKhPtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23page_cur_insert_rec_zipP10page_cur_tPKhPtP5mtr_t
func F__Z23page_cur_insert_rec_zipP10page_cur_tPKhPtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t
func F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t
func F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm
func F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t
func F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t
func F__Z19rtr_create_rtr_infobbP9que_thr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb
func F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z15sel_node_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15sel_node_createP16mem_block_info_t
func F__Z15sel_node_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL17row_sel_open_pcurP6plan_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17row_sel_open_pcurP6plan_tP5mtr_t
func F__ZL17row_sel_open_pcurP6plan_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView
func F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t
func F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL23row_sel_build_prev_versP8ReadViewP12dict_index_tPhPPtPP16mem_block_info_tS8_PS3_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23row_sel_build_prev_versP8ReadViewP12dict_index_tPhPPtPP16mem_block_info_tS8_PS3_P5mtr_t
func F__ZL23row_sel_build_prev_versP8ReadViewP12dict_index_tPhPPtPP16mem_block_info_tS8_PS3_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t
func F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t
func F__ZL27row_sel_sec_rec_is_for_blobmmmmPKhmS0_mmP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN11ib_vcol_rowD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ib_vcol_rowD2Ev
func F__ZN11ib_vcol_rowD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm
func F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_
func F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11purge_sys_t15choose_next_logEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11purge_sys_t15choose_next_logEP5trx_t
func F__ZN11purge_sys_t15choose_next_logEP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL22trx_purge_close_tablesP3THDP11purge_tableb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22trx_purge_close_tablesP3THDP11purge_tableb
func F__ZL22trx_purge_close_tablesP3THDP11purge_tableb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20trx_purge_table_openyP11MDL_context github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20trx_purge_table_openyP11MDL_context
func F__ZL20trx_purge_table_openyP11MDL_context(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRKNS_21piecewise_construct_tENS_5tupleIJRKyEEENSJ_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIy11purge_tableEENS_22__unordered_map_hasherIyS3_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS3_S8_S6_Lb1EEENS_9allocatorIS3_EEE25__emplace_unique_key_argsIyJRyRS2_EEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS3_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN10lock_sys_t14deadlock_checkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10lock_sys_t14deadlock_checkEv
func F__ZN10lock_sys_t14deadlock_checkEv(m *base.Module)

//go:linkname F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t
func F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh
func F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem
func F__Z22lock_rtr_move_rec_listPK11buf_block_tS1_P12rtr_rec_movem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh
func F__Z30lock_rec_store_on_page_infimumPK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t
func F__Z34lock_rec_restore_from_page_infimumRK11buf_block_tPKh9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t
func F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t
func F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm
func F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19dict_mem_table_freeP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19dict_mem_table_freeP12dict_table_t
func F__Z19dict_mem_table_freeP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm
func F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z23dict_mem_foreign_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23dict_mem_foreign_createv
func F__Z23dict_mem_foreign_createv(m *base.Module) int32

//go:linkname F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv
func F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv
func F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__ZL28dict_mem_fill_vcol_has_indexPK12dict_index_tPPNSt3__23setIP12dict_v_col_tNS2_4lessIS5_EE12ut_allocatorIS5_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL28dict_mem_fill_vcol_has_indexPK12dict_index_tPPNSt3__23setIP12dict_v_col_tNS2_4lessIS5_EE12ut_allocatorIS5_Lb1EEEE
func F__ZL28dict_mem_fill_vcol_has_indexPK12dict_index_tPPNSt3__23setIP12dict_v_col_tNS2_4lessIS5_EE12ut_allocatorIS5_Lb1EEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19dict_mem_index_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19dict_mem_index_freeP12dict_index_t
func F__Z19dict_mem_index_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea9partition15rollback_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7btr_sea9partition15rollback_insertEv
func F__ZN7btr_sea9partition15rollback_insertEv(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea9partition6insertEjPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7btr_sea9partition6insertEjPKh
func F__ZN7btr_sea9partition6insertEjPKh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7btr_sea9partition26cleanup_after_erase_finishEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7btr_sea9partition26cleanup_after_erase_finishEv
func F__ZN7btr_sea9partition26cleanup_after_erase_finishEv(m *base.Module, l0 int32) int32

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj
func F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t
func F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj
func F__ZL32btr_search_build_page_hash_indexP12dict_index_tP11buf_block_tRN7btr_sea9partitionEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb
func F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t
func F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname F__Z16btr_read_autoincP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16btr_read_autoincP12dict_index_t
func F__Z16btr_read_autoincP12dict_index_t(m *base.Module, l0 int32) int64

//go:linkname F__Z17btr_write_autoincP5trx_tP12dict_index_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17btr_write_autoincP5trx_tP12dict_index_tyb
func F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t
func F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t
func F__ZL24fsp_try_extend_data_fileP11fil_space_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t
func F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t
func F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t
func F__ZL13fsp_free_pageP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t
func F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t
func F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t
func F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17IndexDefragmenter15get_child_pagesEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17IndexDefragmenter15get_child_pagesEP11buf_block_t
func F__ZN17IndexDefragmenter15get_child_pagesEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12PageOperatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12PageOperatorD2Ev
func F__ZN12PageOperatorD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL17fseg_validate_lowP11fil_space_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17fseg_validate_lowP11fil_space_tP12dict_index_tP5mtr_t
func F__ZL17fseg_validate_lowP11fil_space_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12PageOperator13save_old_pageEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12PageOperator13save_old_pageEP11buf_block_t
func F__ZN12PageOperator13save_old_pageEP11buf_block_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4flstL14remove_prepareERK11buf_block_tjjP5mtr_tPPS0_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4flstL14remove_prepareERK11buf_block_tjjP5mtr_tPPS0_S6_
func F__ZN4flstL14remove_prepareERK11buf_block_tjjP5mtr_tPPS0_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4flstL14append_prepareERK11buf_block_ttjP5mtr_tPPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4flstL14append_prepareERK11buf_block_ttjP5mtr_tPPS0_
func F__ZN4flstL14append_prepareERK11buf_block_ttjP5mtr_tPPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4flstL15remove_completeEP11buf_block_ttPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4flstL15remove_completeEP11buf_block_ttPhP5mtr_t
func F__ZN4flstL15remove_completeEP11buf_block_ttPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4flstL15append_completeEP11buf_block_ttS1_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4flstL15append_completeEP11buf_block_ttS1_tP5mtr_t
func F__ZN4flstL15append_completeEP11buf_block_ttS1_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv
func F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv(m *base.Module, l0 int32)

//go:linkname F__ZN11buf_dblwr_t21flush_buffered_writesEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11buf_dblwr_t21flush_buffered_writesEm
func F__ZN11buf_dblwr_t21flush_buffered_writesEm(m *base.Module, l0 int32) int32

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb
func F__Z15fil_encrypt_bufP17fil_space_crypt_tmmPKhmPhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo11flush_up_toEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11flush_up_toEyj
func F__ZN20fsp_binlog_page_fifo11flush_up_toEyj(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy
func F__ZN20fsp_binlog_page_fifo12do_fdatasyncEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS
func F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN19binlog_chunk_readerD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19binlog_chunk_readerD2Ev
func F__ZN19binlog_chunk_readerD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19binlog_chunk_reader4seekEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19binlog_chunk_reader4seekEyy
func F__ZN19binlog_chunk_reader4seekEyy(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy
func F__ZL15read_gtid_stateP19binlog_chunk_readerP21rpl_binlog_state_basePy(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18mlog_decode_varintPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18mlog_decode_varintPKh
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE
func F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE(m *base.Module, l0 int32)

//go:linkname F__ZL20log_record_corruptedv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20log_record_corruptedv
func F__ZL20log_record_corruptedv(m *base.Module) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10recv_sys_t14set_corrupt_fsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t14set_corrupt_fsEv
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t
func F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIj11file_name_tEEPvEELb1EE8allocateEmPKS6_jbb(m *base.Module) int32

//go:linkname F__ZNK11fil_space_t13set_corruptedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11fil_space_t13set_corruptedEv
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z21fil_flush_file_spacesv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_flush_file_spacesv
func F__Z21fil_flush_file_spacesv(m *base.Module)

//go:linkname F__ZN11fil_space_t19acquire_and_prepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t19acquire_and_prepareEv
func F__ZN11fil_space_t19acquire_and_prepareEv(m *base.Module, l0 int32) int32

//go:linkname F__Z14fil_space_freejb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fil_space_freejb
func F__Z14fil_space_freejb(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z33fil_space_set_recv_size_and_flagsjjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z33fil_space_set_recv_size_and_flagsjjj
func F__Z33fil_space_set_recv_size_and_flagsjjj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21fil_delete_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fil_delete_tablespacej
func F__Z21fil_delete_tablespacej(m *base.Module, l0 int32) int32

//go:linkname F__ZN14RemoteDatafileD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14RemoteDatafileD2Ev
func F__ZN14RemoteDatafileD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z15fil_crypt_checkP17fil_space_crypt_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fil_crypt_checkP17fil_space_crypt_tPKc
func F__Z15fil_crypt_checkP17fil_space_crypt_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22os_file_create_tmpfilev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22os_file_create_tmpfilev
func F__Z22os_file_create_tmpfilev(m *base.Module) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_get_sizei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_get_sizei
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z13os_aio_resizemm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13os_aio_resizemm
func F__Z13os_aio_resizemm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_
func F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_page_t5flushEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10buf_page_t5flushEP11fil_space_t
func F__ZN10buf_page_t5flushEP11fil_space_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t11flush_freedEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t11flush_freedEb
func F__ZN11fil_space_t11flush_freedEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22buf_flush_discard_pageP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22buf_flush_discard_pageP10buf_page_t
func F__ZL22buf_flush_discard_pageP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z14buf_flush_waityb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14buf_flush_waityb
func F__Z14buf_flush_waityb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZNK10buf_pool_t16print_flush_infoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10buf_pool_t16print_flush_infoEv
func F__ZNK10buf_pool_t16print_flush_infoEv(m *base.Module)

//go:linkname F__Z19log_make_checkpointv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19log_make_checkpointv
func F__Z19log_make_checkpointv(m *base.Module)

//go:linkname F__ZNK15mtr_memo_slot_t7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK15mtr_memo_slot_t7releaseEv
func F__ZNK15mtr_memo_slot_t7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t4initEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t4initEP11buf_block_t
func F__ZN5mtr_t4initEP11buf_block_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t4freeERK11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t4freeERK11fil_space_tj
func F__ZN5mtr_t4freeERK11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z16page_set_autoincP11buf_block_tyP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16page_set_autoincP11buf_block_tyP5mtr_tb
func F__Z16page_set_autoincP11buf_block_tyP5mtr_tb(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname F__Z11page_createP11buf_block_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11page_createP11buf_block_tP5mtr_tb
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t
func F__Z15page_create_zipP11buf_block_tP12dict_index_tmyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32)

//go:linkname F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t
func F__Z31page_copy_rec_list_end_no_locksP11buf_block_tPKhP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_
func F__Z29btr_pcur_copy_stored_positionP10btr_pcur_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t
func F__Z19dict_load_table_lowP5mtr_tbPKhPP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17dict_foreign_freeP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17dict_foreign_freeP14dict_foreign_t
func F__Z17dict_foreign_freeP14dict_foreign_t(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6logger5writeEPKcl github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6logger5writeEPKcl
func F__ZN2ib6logger5writeEPKcl(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm
func F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11mdl_releaseP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11mdl_releaseP3THDP10MDL_ticket
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE
func F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m *base.Module, l0 int32) int32

//go:linkname F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket
func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12dict_table_t12add_to_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12dict_table_t12add_to_cacheEv
func F__ZN12dict_table_t12add_to_cacheEv(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t15evict_table_LRUEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t15evict_table_LRUEb
func F__ZN10dict_sys_t15evict_table_LRUEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm
func F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string
func F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t
func F__Z23dict_index_add_to_cacheRP12dict_index_tmPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t
func F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m *base.Module, l0 int32)

//go:linkname F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_
func F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_
func F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZL25dict_foreign_error_reportP8_IO_FILEP14dict_foreign_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL25dict_foreign_error_reportP8_IO_FILEP14dict_foreign_tPKc
func F__ZL25dict_foreign_error_reportP8_IO_FILEP14dict_foreign_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm
func F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12dict_fs2utf8PKcPcmS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dict_fs2utf8PKcPcmS1_m
func F__Z12dict_fs2utf8PKcPcmS1_m(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16row_log_allocatePK5trx_tP12dict_index_tP12dict_table_tbPK8dtuple_tPKmPKcPK5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16row_log_allocatePK5trx_tP12dict_index_tP12dict_table_tbPK8dtuple_tPKmPKcPK5TABLEb
func F__Z16row_log_allocatePK5trx_tP12dict_index_tP12dict_table_tbPK8dtuple_tPKmPKcPK5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format
func F__ZL30rec_init_offsets_comp_ordinaryILb0ELb0EEvPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE15rec_leaf_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb
func F__ZL38rec_get_converted_size_comp_prefix_lowILb0ELb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm
func F__Z25rec_convert_dtuple_to_recPhPK12dict_index_tPK8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t
func F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t
func F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print
func F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb(m *base.Module) int32

//go:linkname F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t
func F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z19page_zip_decompressP14page_zip_des_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19page_zip_decompressP14page_zip_des_tPhm
func F__Z19page_zip_decompressP14page_zip_des_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t
func F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN5mtr_t7memmoveERK11buf_block_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7memmoveERK11buf_block_tmmm
func F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb
func F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14buf_dump_startv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14buf_dump_startv
func F__Z14buf_dump_startv(m *base.Module)

//go:linkname F__ZN15page_hash_latch15write_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15page_hash_latch15write_lock_waitEv
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z21buf_page_is_corruptedbPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21buf_page_is_corruptedbPKhj
func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE
func F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12buf_relocateP10buf_page_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12buf_relocateP10buf_page_tS0_
func F__ZL12buf_relocateP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23buf_page_optimistic_fixP11buf_block_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23buf_page_optimistic_fixP11buf_block_t9page_id_t
func F__Z23buf_page_optimistic_fixP11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t
func F__Z23buf_page_optimistic_getP11buf_block_t14rw_lock_type_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t
func F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_add_blockP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17buf_LRU_add_blockP10buf_page_tb
func F__Z17buf_LRU_add_blockP10buf_page_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23buf_unzip_LRU_add_blockP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23buf_unzip_LRU_add_blockP11buf_block_tm
func F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m *base.Module, l0 int32)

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

//go:linkname F_srv_purge_worker_task_low github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_srv_purge_worker_task_low
func F_srv_purge_worker_task_low(m *base.Module)

//go:linkname F__ZL11release_thdP5trx_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL11release_thdP5trx_tPv
func F__ZL11release_thdP5trx_tPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10log_file_t5writeEyN3st_4spanIKhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10log_file_t5writeEyN3st_4spanIKhEE
func F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN5log_t6attachE10log_file_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5log_t6attachE10log_file_ty
func F__ZN5log_t6attachE10log_file_ty(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z17get_log_file_pathPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17get_log_file_pathPKc
func F__Z17get_log_file_pathPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_pool_t23get_oldest_modificationEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10buf_pool_t23get_oldest_modificationEy
func F__ZN10buf_pool_t23get_oldest_modificationEy(m *base.Module, l0 int64) int64

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_
func F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL16delete_log_filesv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16delete_log_filesv
func F__ZL16delete_log_filesv(m *base.Module)

//go:linkname F__ZN10dict_sys_t4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t4lockEv
func F__ZN10dict_sys_t4lockEv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t
func F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv
func F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t4findEP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t4findEP5trx_tyb
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9mtr_buf_t4pushEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9mtr_buf_t4pushEPKhj
func F__ZN9mtr_buf_t4pushEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5trx_t14commit_cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t14commit_cleanupEv
func F__ZN5trx_t14commit_cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t14commit_persistEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t14commit_persistEv
func F__ZN5trx_t14commit_persistEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z31trx_start_if_not_started_xa_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31trx_start_if_not_started_xa_lowP5trx_tb
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28trx_start_if_not_started_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28trx_start_if_not_started_lowP5trx_tb
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t
func F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18field_store_stringP5FieldPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18field_store_stringP5FieldPKc
func F__ZL18field_store_stringP5FieldPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24i_s_sys_tablespaces_fillP3THDRK11fil_space_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24i_s_sys_tablespaces_fillP3THDRK11fil_space_tP5TABLE
func F__ZL24i_s_sys_tablespaces_fillP3THDRK11fil_space_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17thd_innodb_tmpdirP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17thd_innodb_tmpdirP3THD
func F__Z17thd_innodb_tmpdirP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z15dtype_get_mblenmmPjS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15dtype_get_mblenmmPjS_
func F__Z15dtype_get_mblenmmPjS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z30innobase_get_int_col_max_valuePK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z30innobase_get_int_col_max_valuePK5Field
func F__Z30innobase_get_int_col_max_valuePK5Field(m *base.Module, l0 int32) int64

//go:linkname F__Z11ib_senderrfP3THD14ib_log_level_tjz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11ib_senderrfP3THD14ib_log_level_tjz
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t
func F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11ha_innobase14build_templateEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase14build_templateEb
func F__ZN11ha_innobase14build_templateEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t
func F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z32innodb_base_col_setup_for_storedPK12dict_table_tPK5FieldP12dict_s_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z32innodb_base_col_setup_for_storedPK12dict_table_tPK5FieldP12dict_s_col_t
func F__Z32innodb_base_col_setup_for_storedPK12dict_table_tPK5FieldP12dict_s_col_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19create_table_info_t26create_options_are_invalidEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19create_table_info_t26create_options_are_invalidEv
func F__ZN19create_table_info_t26create_options_are_invalidEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19create_table_info_t19check_table_optionsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19create_table_info_t19check_table_optionsEv
func F__ZN19create_table_info_t19check_table_optionsEv(m *base.Module, l0 int32) int32

//go:linkname F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD
func F__Z26innobase_fts_load_stopwordP12dict_table_tP5trx_tP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11ha_innobase21is_innodb_strict_modeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11ha_innobase21is_innodb_strict_modeEP3THD
func F__ZN11ha_innobase21is_innodb_strict_modeEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN19create_table_info_t20innobase_table_flagsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19create_table_info_t20innobase_table_flagsEv
func F__ZN19create_table_info_t20innobase_table_flagsEv(m *base.Module, l0 int32) int32

//go:linkname F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t
func F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19innodb_convert_namePK15charset_info_st25st_mysql_const_lex_stringPc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19innodb_convert_namePK15charset_info_st25st_mysql_const_lex_stringPc
func F__Z19innodb_convert_namePK15charset_info_st25st_mysql_const_lex_stringPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_
func F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb
func F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_
func F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m *base.Module) int32

//go:linkname F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t
func F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE
func F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE
func F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m *base.Module, l0 int32)

//go:linkname F__Z37innobase_report_computed_value_failedP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z37innobase_report_computed_value_failedP8dtuple_t
func F__Z37innobase_report_computed_value_failedP8dtuple_t(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_
func F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb
func F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z7ib_errfP3THD14ib_log_level_tjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z7ib_errfP3THD14ib_log_level_tjPKcz
func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Transparent_file9init_buffEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Transparent_file9init_buffEi
func F__ZN16Transparent_file9init_buffEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Transparent_file9read_nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Transparent_file9read_nextEv
func F__ZN16Transparent_file9read_nextEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN16Transparent_file9get_valueEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Transparent_file9get_valueEy
func F__ZN16Transparent_file9get_valueEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_hp_rb_pack_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_hp_rb_pack_key
func F_hp_rb_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_heap_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_heap_create
func F_heap_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_heap_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_heap_rkey
func F_heap_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info
func F__ZL27heap_prepare_hp_create_infoP5TABLEbP19st_heap_create_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_myrg_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_myrg_rkey
func F_myrg_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN17Field_assoc_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Field_assoc_arrayD2Ev
func F__ZN17Field_assoc_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_
func F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Field_assoc_array14element_by_keyEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_assoc_array14element_by_keyEP3THDP6String
func F__ZN17Field_assoc_array14element_by_keyEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Field_assoc_array15create_packableEP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Field_assoc_array15create_packableEP3THDP5Field
func F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b
func F__ZN17Field_assoc_array21get_next_or_prior_keyEPK6StringPS0_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item
func F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Field_sys_refcursor14update_to_nullEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Field_sys_refcursor14update_to_nullEb
func F__ZN19Field_sys_refcursor14update_to_nullEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN19Field_sys_refcursor22update_to_not_null_refEy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Field_sys_refcursor22update_to_not_null_refEy
func F__ZN19Field_sys_refcursor22update_to_not_null_refEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN5Inet612ascii_to_fbtEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Inet612ascii_to_fbtEPKcm
func F__ZN5Inet612ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL5inet4v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL5inet4v
func F__ZL5inet4v(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN11MDL_context12clone_ticketEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11MDL_context12clone_ticketEP11MDL_request
func F__ZN11MDL_context12clone_ticketEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket
func F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type
func F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11MDL_context27release_transactional_locksEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context27release_transactional_locksEP3THD
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration
func F__ZN11MDL_context17set_lock_durationEP10MDL_ticket17enum_mdl_duration(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12trans_commitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12trans_commitP3THD
func F__Z12trans_commitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14trans_rollbackP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14trans_rollbackP3THD
func F__Z14trans_rollbackP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z23trans_rollback_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23trans_rollback_implicitP3THD
func F__Z23trans_rollback_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv
func F__ZN10JOIN_CACHE24get_min_join_buffer_sizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10DsMrr_impl20close_second_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10DsMrr_impl20close_second_handlerEv
func F__ZN10DsMrr_impl20close_second_handlerEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl10dsmrr_nextEPPv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10DsMrr_impl10dsmrr_nextEPPv
func F__ZN10DsMrr_impl10dsmrr_nextEPPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate
func F__ZN10DsMrr_impl16dsmrr_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int64

//go:linkname F__Z22uses_index_fields_onlyP4ItemP5TABLEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22uses_index_fields_onlyP4ItemP5TABLEjb
func F__Z22uses_index_fields_onlyP4ItemP5TABLEjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z29is_materialization_applicableP3THDP17Item_in_subselectP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z29is_materialization_applicableP3THDP17Item_in_subselectP13st_select_lex
func F__Z29is_materialization_applicableP3THDP17Item_in_subselectP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE
func F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN11Json_writer10add_memberEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer10add_memberEPKcm
func F__ZN11Json_writer10add_memberEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Json_writer6add_llEx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Json_writer6add_llEx
func F__ZN11Json_writer6add_llEx(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer16add_unquoted_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer16add_unquoted_strEPKcm
func F__ZN11Json_writer16add_unquoted_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN17Gtid_index_writer22alloc_level_if_missingEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Gtid_index_writer22alloc_level_if_missingEj
func F__ZN17Gtid_index_writer22alloc_level_if_missingEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Gtid_index_writer15do_write_recordEjjPK8rpl_gtidj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Gtid_index_writer15do_write_recordEjjPK8rpl_gtidj
func F__ZN17Gtid_index_writer15do_write_recordEjjPK8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN15Gtid_index_base10alloc_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Gtid_index_base10alloc_pageEv
func F__ZN15Gtid_index_base10alloc_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Explain_queryC2EP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Explain_queryC2EP3THDP11st_mem_root
func F__ZN13Explain_queryC2EP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort
func F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj
func F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11String_list10append_strEP11st_mem_rootPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11String_list10append_strEP11st_mem_rootPKc
func F__ZN11String_list10append_strEP11st_mem_rootPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z24my_timestamp_from_binaryP10my_timevalPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24my_timestamp_from_binaryP10my_timevalPKhj
func F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string
func F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation
func F__ZN45Lex_exact_charset_extended_collation_attrs_st21merge_exact_collationERK19Lex_exact_collation(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN45Lex_exact_charset_extended_collation_attrs_st23merge_context_collationEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st
func F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset
func F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19DTCollation_numeric9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19DTCollation_numeric9singletonEv
func F__ZN19DTCollation_numeric9singletonEv(m *base.Module) int32

//go:linkname F__ZNK12Type_handler26is_traditional_scalar_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler26is_traditional_scalar_typeEv
func F__ZNK12Type_handler26is_traditional_scalar_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10String_ptrC2EP4ItemP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10String_ptrC2EP4ItemP6String
func F__ZN10String_ptrC2EP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4VDec3setEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4VDec3setEP4Item
func F__ZN4VDec3setEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej
func F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj
func F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5VSec9C2EP3THDP4ItemPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5VSec9C2EP3THDP4ItemPKcy
func F__ZN5VSec9C2EP3THDP4ItemPKcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj
func F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm
func F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t
func F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Datetime19round_or_invalidateEP3THDjPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Datetime19round_or_invalidateEP3THDjPi
func F__ZN8Datetime19round_or_invalidateEP3THDjPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t
func F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj
func F__ZN19Type_std_attributes27aggregate_attributes_stringERK25st_mysql_const_lex_stringPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys
func F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK24Type_handler_blob_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK24Type_handler_blob_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj
func F__ZNK24Type_handler_blob_common31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8DatetimeC2EP3THDP4Item
func F__ZN8DatetimeC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Type_handler22print_item_value_csstrEP3THDP4ItemP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12Type_handler22print_item_value_csstrEP3THDP4ItemP6String
func F__ZNK12Type_handler22print_item_value_csstrEP3THDP4ItemP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10StringPack6unpackEPhPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10StringPack6unpackEPhPKhS2_j
func F__ZNK10StringPack6unpackEPhPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN24Type_handler_json_common15type_collectionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN24Type_handler_json_common15type_collectionEv
func F__ZN24Type_handler_json_common15type_collectionEv(m *base.Module) int32

//go:linkname F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item
func F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__ZN11TDC_element12flush_unusedEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11TDC_element12flush_unusedEb
func F__ZN11TDC_element12flush_unusedEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16tdc_remove_tableP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16tdc_remove_tableP3THDPKcS2_
func F__Z16tdc_remove_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11TDC_element5flushEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TDC_element5flushEP3THDb
func F__ZN11TDC_element5flushEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16get_frame_cursorP3THDP11Window_specb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16get_frame_cursorP3THDP11Window_specb
func F__Z16get_frame_cursorP3THDP11Window_specb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_
func F__ZN30Frame_range_current_row_bottomC2EP3THDP10SQL_I_ListI8st_orderES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE
func F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19compute_window_funcP3THDR4ListI16Item_window_funcERS1_I14Cursor_managerEP5TABLEP9SORT_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19compute_window_funcP3THDR4ListI16Item_window_funcERS1_I14Cursor_managerEP5TABLEP9SORT_INFO
func F__Z19compute_window_funcP3THDR4ListI16Item_window_funcERS1_I14Cursor_managerEP5TABLEP9SORT_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN21Partition_read_cursor4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN21Partition_read_cursor4nextEv
func F__ZN21Partition_read_cursor4nextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Table_read_cursor5fetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Table_read_cursor5fetchEv
func F__ZN17Table_read_cursor5fetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy
func F__ZN12With_element28check_dependencies_in_selectEP13st_select_lexP17st_unit_ctxt_elembPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3LEX36prepare_unreferenced_in_with_clausesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX36prepare_unreferenced_in_with_clausesEv
func F__ZN3LEX36prepare_unreferenced_in_with_clausesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE
func F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD21open_temporary_tablesEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD21open_temporary_tablesEP10TABLE_LIST
func F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_
func F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE
func F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL16add_id_to_bufferP6StringPK34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL16add_id_to_bufferP6StringPK34st_mysql_const_unsigned_lex_string
func F__ZL16add_id_to_bufferP6StringPK34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18table_value_constr8optimizeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18table_value_constr8optimizeEP3THD
func F__ZN18table_value_constr8optimizeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18table_value_constr4execEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18table_value_constr4execEP13st_select_lex
func F__ZN18table_value_constr4execEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st
func F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN15Opt_trace_startD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Opt_trace_startD2Ev
func F__ZN15Opt_trace_startD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer14add_table_nameEPK13st_join_table
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9XID_STATE14er_xaer_rmfailEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9XID_STATE14er_xaer_rmfailEv
func F__ZNK9XID_STATE14er_xaer_rmfailEv(m *base.Module, l0 int32)

//go:linkname F__ZNK9XID_STATE24check_has_uncommitted_xaEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9XID_STATE24check_has_uncommitted_xaEv
func F__ZNK9XID_STATE24check_has_uncommitted_xaEv(m *base.Module, l0 int32) int32

//go:linkname F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E
func F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24read_hex_bucket_endpointP16st_json_engine_tP5FieldP6StringPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24read_hex_bucket_endpointP16st_json_engine_tP5FieldP6StringPPKc
func F__Z24read_hex_bucket_endpointP16st_json_engine_tP5FieldP6StringPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr
func F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule
func F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z12get_qb_hintsP13Parse_context github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12get_qb_hintsP13Parse_context
func F__Z12get_qb_hintsP13Parse_context(m *base.Module, l0 int32) int32

//go:linkname F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb
func F__Z14hint_key_statePK3THDPK5TABLEj14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23resolve_optimizer_hintsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX23resolve_optimizer_hintsEv
func F__ZN3LEX23resolve_optimizer_hintsEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path9from_textERK16system_variablesP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path9from_textERK16system_variablesP6String
func F__ZN8Sql_path9from_textERK16system_variablesP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK8Sql_path11lex_cstringEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK8Sql_path11lex_cstringEP11st_mem_root
func F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)
