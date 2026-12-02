package p2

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

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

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

//go:linkname F___unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___unlock
func F___unlock(m *base.Module, l0 int32)

//go:linkname F___fwritex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___fwritex
func F___fwritex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___lctrans_cur github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___lctrans_cur
func F___lctrans_cur(m *base.Module, l0 int32) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F_vfprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_vfprintf
func F_vfprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vsnprintf
func F_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F_sched_yield github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sched_yield
func F_sched_yield(m *base.Module)

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlmalloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dlmalloc
func F_dlmalloc(m *base.Module, l0 int32) int32

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_calloc
func F_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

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

//go:linkname F___wasilibc_nocwd___wasilibc_unlinkat github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasilibc_nocwd___wasilibc_unlinkat
func F___wasilibc_nocwd___wasilibc_unlinkat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_readlink
func F_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_stat
func F_stat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_utime github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_utime
func F_utime(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rmdir github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rmdir
func F_rmdir(m *base.Module, l0 int32) int32

//go:linkname F_mkdir github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mkdir
func F_mkdir(m *base.Module, l0 int32) int32

//go:linkname F_opendir github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_opendir
func F_opendir(m *base.Module, l0 int32) int32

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

//go:linkname F_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fclose
func F_fclose(m *base.Module, l0 int32) int32

//go:linkname F___overflow github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___overflow
func F___overflow(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F___wrap_open github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wrap_open
func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_pread
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wrap_pwrite
func F___wrap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_posix_memalign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_posix_memalign
func F___wrap_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_mmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_mmap
func F___wrap_mmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F___abort_message github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___abort_message
func F___abort_message(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm
func F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m *base.Module, l0 int32) int32

//go:linkname F_logAPIs github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_logAPIs
func F_logAPIs(m *base.Module) int32

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___cxa_throw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___cxa_throw
func F___cxa_throw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_begin_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_begin_catch
func F___cxa_begin_catch(m *base.Module, l0 int32) int32

//go:linkname F___cxa_end_catch github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___cxa_end_catch
func F___cxa_end_catch(m *base.Module)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_uncaught_exceptions github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_uncaught_exceptions
func F___cxa_uncaught_exceptions(m *base.Module) int32

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

//go:linkname F__ZnwmRKSt9nothrow_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZnwmRKSt9nothrow_t
func F__ZnwmRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_wait github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pthread_cond_wait
func F_pthread_cond_wait(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_broadcast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pthread_cond_broadcast
func F_pthread_cond_broadcast(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_acquire github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_guard_acquire
func F___cxa_guard_acquire(m *base.Module, l0 int32) int32

//go:linkname F___cxa_guard_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___cxa_guard_abort
func F___cxa_guard_abort(m *base.Module, l0 int32)

//go:linkname F_wcslen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wcslen
func F_wcslen(m *base.Module, l0 int32) int32

//go:linkname F___uflow github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___uflow
func F___uflow(m *base.Module, l0 int32) int32

//go:linkname F___intscan github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___intscan
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F_strtoull github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtoull
func F_strtoull(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strtol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtol
func F_strtol(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F___fputwc_unlocked github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___fputwc_unlocked
func F___fputwc_unlocked(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7reserveEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7reserveEm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7reserveEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb1EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE17__assign_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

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

//go:linkname F___pthread_rwlock_wrlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_wrlock
func F___pthread_rwlock_wrlock(m *base.Module, l0 int32)

//go:linkname F___pthread_rwlock_tryrdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_rwlock_tryrdlock
func F___pthread_rwlock_tryrdlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_rdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_rdlock
func F___pthread_rwlock_rdlock(m *base.Module, l0 int32)

//go:linkname F___pthread_join github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_join
func F___pthread_join(m *base.Module, l0 int32) int32

//go:linkname F_sysconf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sysconf
func F_sysconf(m *base.Module, l0 int32) int32

//go:linkname F_clock_nanosleep github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_clock_nanosleep
func F_clock_nanosleep(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt13exception_ptrD2Ev
func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26thread6detachEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__26thread6detachEv
func F__ZNSt3__26thread6detachEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26thread20hardware_concurrencyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26thread20hardware_concurrencyEv
func F__ZNSt3__26thread20hardware_concurrencyEv(m *base.Module) int32

//go:linkname F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__219__thread_local_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__219__thread_local_dataEv
func F__ZNSt3__219__thread_local_dataEv(m *base.Module) int32

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__thread_structD2Ev
func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZL10send_frameRK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL10send_frameRK5Frame
func F__ZL10send_frameRK5Frame(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager8pickDataER5FrameRm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7Manager8pickDataER5FrameRm
func F__ZN7Manager8pickDataER5FrameRm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager4openERK5FrameEUlvE_EEENS3_ISB_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_message_stderr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_message_stderr
func F_my_message_stderr(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pthread_cond_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pthread_cond_init
func F_pthread_cond_init(m *base.Module, l0 int32) int32

//go:linkname F_d2b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2b
func F_d2b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pow5mult github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pow5mult
func F_pow5mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mult github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mult
func F_mult(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lshift github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_lshift
func F_lshift(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_multadd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_multadd
func F_multadd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_diff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_diff
func F_diff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_ucs2
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_my_uca_strnncollsp_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_strnncollsp_onelevel_utf32
func F_my_uca_strnncollsp_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnxfrm_onelevel_utf32
func F_my_uca_strnxfrm_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnxfrm_onelevel_utf16
func F_my_uca_strnxfrm_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnxfrm_nopad_onelevel_utf16
func F_my_uca_strnxfrm_nopad_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_wildcmp_utf8mb3_general_ci_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_wildcmp_utf8mb3_general_ci_impl
func F_my_wildcmp_utf8mb3_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_wildcmp_utf8mb4_general_as_ci_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_wildcmp_utf8mb4_general_as_ci_impl
func F_my_wildcmp_utf8mb4_general_as_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_get_err_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_get_err_msg
func F_my_get_err_msg(m *base.Module, l0 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_error_register github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_error_register
func F_my_error_register(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_error_unregister github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_error_unregister
func F_my_error_unregister(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fdatasync github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fdatasync
func F_fdatasync(m *base.Module, l0 int32) int32

//go:linkname F_strend github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strend
func F_strend(m *base.Module, l0 int32) int32

//go:linkname F_my_getwd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_getwd
func F_my_getwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_test_if_hard_path github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_test_if_hard_path
func F_test_if_hard_path(m *base.Module, l0 int32) int32

//go:linkname F_is_prefix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_is_prefix
func F_is_prefix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_load_path github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_load_path
func F_my_load_path(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_realpath github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_realpath
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_cleanup_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_cleanup_dirname
func F_cleanup_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unpack_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_unpack_dirname
func F_unpack_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_once_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_once_alloc
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_once_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_once_strdup
func F_my_once_strdup(m *base.Module, l0 int32) int32

//go:linkname F_my_large_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_large_malloc
func F_my_large_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_virtual_mem_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_virtual_mem_commit
func F_my_virtual_mem_commit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_virtual_mem_decommit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_virtual_mem_decommit
func F_my_virtual_mem_decommit(m *base.Module, l0 int32)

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

//go:linkname F_lex_string_casedn_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lex_string_casedn_root
func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_alloc_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_alloc_dynamic
func F_alloc_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_pop_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pop_dynamic
func F_pop_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_get_dynamic
func F_get_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

//go:linkname F_freeze_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_freeze_size
func F_freeze_size(m *base.Module, l0 int32)

//go:linkname F_mem_root_dynamic_array_init github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mem_root_dynamic_array_init
func F_mem_root_dynamic_array_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_mem_root_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mem_root_allocate_dynamic
func F_mem_root_allocate_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_sort github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_hash_sort
func F_my_hash_sort(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_init2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_init2
func F_my_hash_init2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_my_hash_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_hash_free
func F_my_hash_free(m *base.Module, l0 int32)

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

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcasecmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_strcasecmp
func F_strcasecmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_readdir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_readdir
func F_readdir(m *base.Module, l0 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fstat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fstat
func F_fstat(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_init_state_maps github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_init_state_maps
func F_init_state_maps(m *base.Module, l0 int32) int32

//go:linkname F_add_compiled_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_add_compiled_collation
func F_add_compiled_collation(m *base.Module, l0 int32) int32

//go:linkname F_free_charsets github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_free_charsets
func F_free_charsets(m *base.Module)

//go:linkname F_my_read_charset_file github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_read_charset_file
func F_my_read_charset_file(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_get_charset_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_get_charset_name
func F_get_charset_name(m *base.Module, l0 int32) int32

//go:linkname F_get_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_charset
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_collation_get_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_collation_get_by_name
func F_my_collation_get_by_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_charset_by_name
func F_get_charset_by_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_escape_string_for_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_escape_string_for_mysql
func F_escape_string_for_mysql(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

//go:linkname F_my_thread_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_thread_init
func F_my_thread_init(m *base.Module) int32

//go:linkname F_my_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_malloc
func F_my_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_free github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_free
func F_my_free(m *base.Module, l0 int32)

//go:linkname F_my_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_strdup
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_strndup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_strndup
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_string_repertoire github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_string_repertoire
func F_my_string_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_convert_using_func github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_convert_using_func
func F_my_convert_using_func(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_ci_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_ci_alloc
func F_my_ci_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_wildcmp_bin_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_wildcmp_bin_impl
func F_my_wildcmp_bin_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_vsnprintf_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_vsnprintf_ex
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_vsnprintf
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_fprintf
func F_my_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_vsscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_vsscanf
func F_vsscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_make_salt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_make_salt
func F_make_salt(m *base.Module, l0 int32)

//go:linkname F_sha256_crypt_r github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sha256_crypt_r
func F_sha256_crypt_r(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_CRL_Entry_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_CRL_Entry_free
func F_CRL_Entry_free(m *base.Module, l0 int32)

//go:linkname F_CheckCertCRL_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_CheckCertCRL_ex
func F_CheckCertCRL_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_IsAtLeastTLSv1_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_IsAtLeastTLSv1_2
func F_IsAtLeastTLSv1_2(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL_Side github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_InitSSL_Side
func F_InitSSL_Side(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_InitSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitSuites
func F_InitSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32)

//go:linkname F_FreeCiphers github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_FreeCiphers
func F_FreeCiphers(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_RsaSign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_RsaSign
func F_RsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_VerifyRsaSign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_VerifyRsaSign
func F_VerifyRsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_InitHandshakeHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitHandshakeHashes
func F_InitHandshakeHashes(m *base.Module, l0 int32) int32

//go:linkname F_FreeAsyncCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_FreeAsyncCtx
func F_FreeAsyncCtx(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_FreeSSL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL
func F_FreeSSL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_HashRaw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_HashRaw
func F_HashRaw(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_HashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HashOutput
func F_HashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_HashInput github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_HashInput
func F_HashInput(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DoClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_DoClientHello
func F_DoClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AddPacketInfo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddPacketInfo
func F_AddPacketInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_MatchSuite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_MatchSuite
func F_MatchSuite(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DecodePrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DecodePrivateKey
func F_DecodePrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ProcessReply github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ProcessReply
func F_ProcessReply(m *base.Module, l0 int32) int32

//go:linkname F_BuildMessage github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildMessage
func F_BuildMessage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_GetCipherNameInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetCipherNameInternal
func F_GetCipherNameInternal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_GetCipherSpec github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_GetCipherSpec
func F_GetCipherSpec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_StoreKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_StoreKeys
func F_StoreKeys(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_DeriveKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DeriveKeys
func F_DeriveKeys(m *base.Module, l0 int32) int32

//go:linkname F_BuildTlsHandshakeHash github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_BuildTlsHandshakeHash
func F_BuildTlsHandshakeHash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_KeyShare_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_KeyShare_FreeAll
func F_TLSX_KeyShare_FreeAll(m *base.Module, l0 int32)

//go:linkname F_TLSX_SupportedVersions_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_TLSX_SupportedVersions_Parse
func F_TLSX_SupportedVersions_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_TLSX_KeyShare_Parse_ClientHello github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_TLSX_KeyShare_Parse_ClientHello
func F_TLSX_KeyShare_Parse_ClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_KeyShare_Use github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_TLSX_KeyShare_Use
func F_TLSX_KeyShare_Use(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_TLSX_KeyShare_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_Process
func F_TLSX_KeyShare_Process(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_Empty github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_Empty
func F_TLSX_KeyShare_Empty(m *base.Module, l0 int32) int32

//go:linkname F_TLSX_PopulateExtensions github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_PopulateExtensions
func F_TLSX_PopulateExtensions(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Parse
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F_fseek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fseek
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fgets github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fgets
func F_fgets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_atoi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_atoi
func F_atoi(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_CipherFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherFinal
func F_wolfSSL_EVP_CipherFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_CipherInit_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_CipherInit_ex
func F_wolfSSL_EVP_CipherInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_CTX_free
func F_wolfSSL_EVP_PKEY_CTX_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_free
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_free
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_DH_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_DH_free
func F_wolfSSL_DH_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EVP_PKEY_CTX_new github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EVP_PKEY_CTX_new
func F_wolfSSL_EVP_PKEY_CTX_new(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_decrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_PKEY_decrypt
func F_wolfSSL_EVP_PKEY_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_RSA_sign_mgf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_RSA_sign_mgf
func F_wolfSSL_RSA_sign_mgf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_ECDSA_sign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ECDSA_sign
func F_wolfSSL_ECDSA_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ECDSA_SIG_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ECDSA_SIG_free
func F_wolfSSL_ECDSA_SIG_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetDhExternal_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SetDhExternal_ex
func F_SetDhExternal_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BN_bin2bn github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BN_bin2bn
func F_wolfSSL_BN_bin2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_evp_digest_pk_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_evp_digest_pk_init
func F_wolfSSL_evp_digest_pk_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_MD_CTX_cleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_MD_CTX_cleanup
func F_wolfSSL_EVP_MD_CTX_cleanup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EC_KEY_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_LoadDer_ex
func F_wolfSSL_EC_KEY_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Indent github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_Indent
func F_Indent(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_PrintHexWithColon github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_PrintHexWithColon
func F_PrintHexWithColon(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_Init
func F_wolfSSL_Init(m *base.Module) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_CertManagerEnableCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_CertManagerEnableCRL
func F_wolfSSL_CertManagerEnableCRL(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_GetSession github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_GetSession
func F_wolfSSL_GetSession(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_NAME_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_copy
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_STORE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_free
func F_wolfSSL_X509_STORE_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_BN_rand github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BN_rand
func F_wolfSSL_BN_rand(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_INTEGER_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_INTEGER_dup
func F_wolfSSL_ASN1_INTEGER_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_OBJECT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_OBJECT_free
func F_wolfSSL_ASN1_OBJECT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_OBJECT_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ASN1_OBJECT_dup
func F_wolfSSL_ASN1_OBJECT_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_d2i_ASN1_OBJECT github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_d2i_ASN1_OBJECT
func F_wolfSSL_d2i_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_free
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_STRING_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_copy
func F_wolfSSL_ASN1_STRING_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_asn1_type_free_value github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfssl_asn1_type_free_value
func F_wolfssl_asn1_type_free_value(m *base.Module, l0 int32)

//go:linkname F_EncryptDerKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_EncryptDerKey
func F_EncryptDerKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfssl_read_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_read_bio
func F_wolfssl_read_bio(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_read
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_GROUP_new_by_curve_name github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_EC_GROUP_new_by_curve_name
func F_wolfSSL_EC_GROUP_new_by_curve_name(m *base.Module, l0 int32) int32

//go:linkname F_d2i_evp_pkey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2i_evp_pkey
func F_d2i_evp_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_d2i_PKCS8_PKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_d2i_PKCS8_PKEY
func F_wolfSSL_d2i_PKCS8_PKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_sk_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_sk_dup
func F_wolfSSL_sk_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_UseSupportedCurve
func F_wolfSSL_UseSupportedCurve(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CTX_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CTX_UseSupportedCurve
func F_wolfSSL_CTX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ssl_set_bio github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ssl_set_bio
func F_ssl_set_bio(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_CertSetupCbWrapper github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CertSetupCbWrapper
func F_CertSetupCbWrapper(m *base.Module, l0 int32) int32

//go:linkname F_CopyString github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_CopyString
func F_CopyString(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ERR_peek_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_ERR_peek_error
func F_wolfSSL_ERR_peek_error(m *base.Module) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_new_ssl github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_BIO_new_ssl
func F_wolfSSL_BIO_new_ssl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_vprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_BIO_vprintf
func F_wolfSSL_BIO_vprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_get_ext_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_X509_get_ext_count
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_set_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_X509_set_ext
func F_wolfSSL_X509_set_ext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_d2i_X509_NAME github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_d2i_X509_NAME
func F_wolfSSL_d2i_X509_NAME(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_loadX509orX509REQFromBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_loadX509orX509REQFromBuffer
func F_loadX509orX509REQFromBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_X509StoreLoadCertBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_X509StoreLoadCertBuffer
func F_X509StoreLoadCertBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_d2i_X509_fp_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_d2i_X509_fp_ex
func F_wolfSSL_d2i_X509_fp_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_d2i_X509_CRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_X509_CRL
func F_wolfSSL_d2i_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_REVOKED_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_REVOKED_free
func F_wolfSSL_X509_REVOKED_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_conf_find_cmd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_conf_find_cmd
func F_wolfssl_conf_find_cmd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_AesDecrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesDecrypt_C
func F_AesDecrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_wc_DecryptPKCS8Key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_DecryptPKCS8Key
func F_wc_DecryptPKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AltNameNew github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_AltNameNew
func F_AltNameNew(m *base.Module, l0 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetCertName github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_GetCertName
func F_GetCertName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Time github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Time
func F_wc_Time(m *base.Module, l0 int32) int64

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_CertGetPubKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CertGetPubKey
func F_wc_CertGetPubKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_SetCert_LoadDer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_SetCert_LoadDer
func F_wc_SetCert_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_StoreECC_DSA_Sig github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_StoreECC_DSA_Sig
func F_StoreECC_DSA_Sig(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_BuildEccKeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_BuildEccKeyDer
func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_EccKeyToPKCS8 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_EccKeyToPKCS8
func F_wc_EccKeyToPKCS8(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeDecodedCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeDecodedCRL
func F_FreeDecodedCRL(m *base.Module, l0 int32)

//go:linkname F_ParseCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ParseCRL
func F_ParseCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_Base64_Decode github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Base64_Decode
func F_Base64_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F__ffc_validate_public_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ffc_validate_public_key
func F__ffc_validate_public_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_DhGenerateKeyPair github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_DhGenerateKeyPair
func F_wc_DhGenerateKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_DhAgree_Sync github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_DhAgree_Sync
func F_wc_DhAgree_Sync(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ecc_map_ex
func F_ecc_map_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ecc_map
func F_ecc_map(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ecc_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ecc_mulmod
func F_ecc_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_ecc_del_point github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_del_point
func F_wc_ecc_del_point(m *base.Module, l0 int32)

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_shared_secret_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_shared_secret_ex
func F_wc_ecc_shared_secret_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ecc_is_point github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ecc_is_point
func F__ecc_is_point(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_make_pub github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_make_pub
func F_wc_ecc_make_pub(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_sign_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_sign_hash
func F_wc_ecc_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_sign_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ed25519_sign_msg_ex
func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ed25519_sign_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_ed25519_sign_msg
func F_wc_ed25519_sign_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_verify_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ed25519_verify_msg
func F_wc_ed25519_verify_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ed25519_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_free
func F_wc_ed25519_free(m *base.Module, l0 int32)

//go:linkname F_wc_ed25519_init github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_ed25519_init
func F_wc_ed25519_init(m *base.Module, l0 int32) int32

//go:linkname F_wc_ed25519_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_check_key
func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ed25519_import_public github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_import_public
func F_wc_ed25519_import_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ed25519_import_private_key_ex
func F_wc_ed25519_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_wc_HmacSetKey_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_HmacSetKey_ex
func F_wc_HmacSetKey_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_HmacKeyHashUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HmacKeyHashUpdate
func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_HKDF_Extract_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Extract_ex
func F_wc_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ClearErrorNodes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ClearErrorNodes
func F_wc_ClearErrorNodes(m *base.Module)

//go:linkname F_wc_RemoveErrorNode github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_RemoveErrorNode
func F_wc_RemoveErrorNode(m *base.Module, l0 int32)

//go:linkname F_wc_ERR_print_errors_cb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ERR_print_errors_cb
func F_wc_ERR_print_errors_cb(m *base.Module, l0 int32, l1 int32)

//go:linkname F_WOLFSSL_ERROR_LINE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_WOLFSSL_ERROR_LINE
func F_WOLFSSL_ERROR_LINE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_Md5Update github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Update
func F_wc_Md5Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Md5Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Md5Final
func F_wc_Md5Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_verify_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PKCS12_verify_ex
func F_wc_PKCS12_verify_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PKCS12_parse_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_PKCS12_parse_ex
func F_wc_PKCS12_parse_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__InitRng
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_Hash_DRBG_Generate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_Hash_DRBG_Generate
func F_Hash_DRBG_Generate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_HealthTest_ex_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RNG_HealthTest_ex_internal
func F_wc_RNG_HealthTest_ex_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_RsaPublicEncryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_RsaPublicEncryptEx
func F_RsaPublicEncryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_RsaPrivateDecryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_RsaPrivateDecryptEx
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_RsaSSL_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_Sign
func F_wc_RsaSSL_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_InitSha_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha_ex
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha256GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha256GetHash
func F_wc_Sha256GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Update
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Final
func F_wc_Sha512Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha512_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitSha512_1
func F_wc_InitSha512_1(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512Free
func F_wc_Sha512Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha384 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha384
func F_wc_InitSha384(m *base.Module, l0 int32) int32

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

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_HashGetDigestSize github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashGetDigestSize
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_Md5Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash_ex
func F_wc_Md5Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ShaHash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ShaHash_ex
func F_wc_ShaHash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha256Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Sha256Hash_ex
func F_wc_Sha256Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha384Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha384Hash_ex
func F_wc_Sha384Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha512Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Hash_ex
func F_wc_Sha512Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Hash
func F_wc_Hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_HashInit_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashInit_ex
func F_wc_HashInit_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PRF github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_PRF
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_PRF_TLSv1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PRF_TLSv1
func F_wc_PRF_TLSv1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_Tls13_HKDF_Extract_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Tls13_HKDF_Extract_ex
func F_wc_Tls13_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_Tls13_HKDF_Expand_Label_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Tls13_HKDF_Expand_Label_ex
func F_wc_Tls13_HKDF_Expand_Label_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F_sp_init_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_init_size
func F_sp_init_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_init_multi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_init_multi
func F_sp_init_multi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_copy
func F_sp_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_cmp
func F_sp_cmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_count_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_count_bits
func F_sp_count_bits(m *base.Module, l0 int32) int32

//go:linkname F_sp_leading_bit github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_leading_bit
func F_sp_leading_bit(m *base.Module, l0 int32) int32

//go:linkname F_sp_cmp_d github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_cmp_d
func F_sp_cmp_d(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_add_d github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_add_d
func F_sp_add_d(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_mod
func F_sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_mul
func F_sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__sp_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mul
func F__sp_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_mulmod
func F_sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mulmod
func F__sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_invmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_invmod
func F_sp_invmod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__sp_mont_red github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_mont_red
func F__sp_mont_red(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_mont_norm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_mont_norm
func F_sp_mont_norm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_exptmod github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_exptmod
func F_sp_exptmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_exptmod_nct github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_exptmod_nct
func F_sp_exptmod_nct(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_sqr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_sqr
func F_sp_sqr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_to_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_to_unsigned_bin
func F_sp_to_unsigned_bin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_tohex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_tohex
func F_sp_tohex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_todecimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_todecimal
func F_sp_todecimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_prime_is_prime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_prime_is_prime_ex
func F_sp_prime_is_prime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_prime_is_prime github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_prime_is_prime
func F_sp_prime_is_prime(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_RsaPublic_2048 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_RsaPublic_2048
func F_sp_RsaPublic_2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_RsaPrivate_2048 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_RsaPrivate_2048
func F_sp_RsaPrivate_2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_sp_RsaPublic_3072 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_RsaPublic_3072
func F_sp_RsaPublic_3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_RsaPrivate_3072 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_RsaPrivate_3072
func F_sp_RsaPrivate_3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_sp_RsaPublic_4096 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_RsaPublic_4096
func F_sp_RsaPublic_4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_sp_4096_sqr_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sqr_81
func F_sp_4096_sqr_81(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_4096_mul_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_4096_mul_81
func F_sp_4096_mul_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_RsaPrivate_4096 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_RsaPrivate_4096
func F_sp_RsaPrivate_4096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_sp_4096_mont_reduce_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sp_4096_mont_reduce_81
func F_sp_4096_mont_reduce_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_bitmap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_bitmap_free
func F_my_bitmap_free(m *base.Module, l0 int32)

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

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_get_path_next github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_get_path_next
func F_json_get_path_next(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strrchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strrchr
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_fopen
func F_my_fopen(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_freopen github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_freopen
func F_my_freopen(m *base.Module, l0 int32) int32

//go:linkname F_my_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fclose
func F_my_fclose(m *base.Module, l0 int32, l1 int32)

//go:linkname F_find_type_eol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_find_type_eol
func F_find_type_eol(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_load_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_load_defaults
func F_my_load_defaults(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_free_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_free_defaults
func F_free_defaults(m *base.Module, l0 int32)

//go:linkname F_handle_options github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_handle_options
func F_handle_options(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_my_rmtree github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_rmtree
func F_my_rmtree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_create_temp_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_create_temp_file
func F_create_temp_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_close_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_close_cached_file
func F_close_cached_file(m *base.Module, l0 int32)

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

//go:linkname F__my_b_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__my_b_read
func F__my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__my_b_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_write
func F__my_b_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_remove_io_thread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_remove_io_thread
func F_remove_io_thread(m *base.Module, l0 int32)

//go:linkname F__my_b_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_get
func F__my_b_get(m *base.Module, l0 int32) int32

//go:linkname F_end_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_io_cache
func F_end_io_cache(m *base.Module, l0 int32) int32

//go:linkname F_init_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_init_tree
func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_delete_tree_element github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_delete_tree_element
func F_delete_tree_element(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_reset_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_reset_tree
func F_reset_tree(m *base.Module, l0 int32)

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_search github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_search
func F_tree_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tree_search_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tree_search_key
func F_tree_search_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_repartition_key_cache_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_repartition_key_cache_internal
func F_repartition_key_cache_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_key_cache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_key_cache_read
func F_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_key_cache_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_key_cache_insert
func F_key_cache_insert(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_init_simple_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_simple_key_cache
func F_init_simple_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_prepare_resize_simple_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_prepare_resize_simple_key_cache
func F_prepare_resize_simple_key_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_dispose
func F__mi_dispose(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_check_index
func F__mi_check_index(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_search
func F__mi_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_get_last_key
func F__mi_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_search_next
func F__mi_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_queue
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_queue_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_queue_insert
func F_queue_insert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_queue_remove github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_queue_remove
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_make_key
func F__mi_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_mi_check_index_tuple_real github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_check_index_tuple_real
func F_mi_check_index_tuple_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_check_unique github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_check_unique
func F_mi_check_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_mi_unique_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_unique_hash
func F_mi_unique_hash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_find_writepos github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_find_writepos
func F__mi_find_writepos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_write_part_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_write_part_record
func F__mi_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_unlink_deleted_block_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_unlink_deleted_block_1
func F_unlink_deleted_block_1(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_update_backward_delete_link_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_update_backward_delete_link_1
func F_update_backward_delete_link_1(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F_delete_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_delete_dynamic_record_1
func F_delete_dynamic_record_1(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__mi_calc_blob_length github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_calc_blob_length
func F__mi_calc_blob_length(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_log github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_log
func F_mi_log(m *base.Module, l0 int32)

//go:linkname F__myisam_log_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__myisam_log_record
func F__myisam_log_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32)

//go:linkname F__mi_ck_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_ck_write_btree
func F__mi_ck_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_enlarge_root
func F__mi_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_insert
func F__mi_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F__mi_split_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_split_page
func F__mi_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mi_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_delete
func F_mi_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_ck_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_ck_real_delete
func F__mi_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_remove_key_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_remove_key_1
func F_remove_key_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_del_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_del_1
func F_del_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F_underflow_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_underflow_1
func F_underflow_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__mi_ft_add github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_ft_add
func F__mi_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__mi_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_ft_del
func F__mi_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ft_simple_get_word
func F_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ftparser_call_initializer
func F_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_update_status github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_update_status
func F_mi_update_status(m *base.Module, l0 int32)

//go:linkname F__mi_readinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_readinfo
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_mark_file_changed
func F__mi_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F_mi_status github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_status
func F_mi_status(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_open github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_open
func F_mi_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_close github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_close
func F_mi_close(m *base.Module, l0 int32) int32

//go:linkname F_mi_yield_and_check_if_killed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_yield_and_check_if_killed
func F_mi_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_date github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_date
func F_get_date(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_b_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_gets
func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_rename_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_rename_with_symlink
func F_my_rename_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_handler_delete_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_handler_delete_with_symlink
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_rlast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rlast
func F_mi_rlast(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_chk_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_chk_key
func F_chk_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_update_state_info
func F_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_delete_all_rows
func F_mi_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_mi_rnext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_rnext
func F_mi_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rnext_same github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mi_rnext_same
func F_mi_rnext_same(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__mi_report_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_report_crashed
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param
func F__ZN9ha_myisam22setup_vcols_for_repairEP22st_handler_check_param(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_pinbox_put_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_pinbox_put_pins
func F_lf_pinbox_put_pins(m *base.Module, l0 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_hash_search
func F_lf_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unlock_lock_and_free_resource github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unlock_lock_and_free_resource
func F_unlock_lock_and_free_resource(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deadlock github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_deadlock
func F_deadlock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FT_WORD_cmp_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FT_WORD_cmp_2
func F_FT_WORD_cmp_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_ft_parse
func F_maria_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wqueue_unlink_from_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wqueue_unlink_from_queue
func F_wqueue_unlink_from_queue(m *base.Module, l0 int32, l1 int32)

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_file_set_null_hooks github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pagecache_file_set_null_hooks
func F_pagecache_file_set_null_hooks(m *base.Module, l0 int32)

//go:linkname F_maria_close github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_close
func F_maria_close(m *base.Module, l0 int32) int32

//go:linkname F__ma_reset_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_reset_state
func F__ma_reset_state(m *base.Module, l0 int32)

//go:linkname F__ma_update_status github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_update_status
func F__ma_update_status(m *base.Module, l0 int32)

//go:linkname F_rand github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_rand
func F_rand(m *base.Module) int32

//go:linkname F_my_rnd_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_rnd_init
func F_my_rnd_init(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_rnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_rnd
func F_my_rnd(m *base.Module, l0 int32) float64

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_bitmap_flush_all github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_bitmap_flush_all
func F__ma_bitmap_flush_all(m *base.Module, l0 int32) int32

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_create_first github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_bitmap_create_first
func F__ma_bitmap_create_first(m *base.Module, l0 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_write_keypage
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_new
func F__ma_new(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ma_seq_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_seq_search
func F__ma_seq_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_kpointer
func F__ma_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_get_last_key
func F__ma_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_check_unique github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_unique
func F__ma_check_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_unique_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unique_hash
func F__ma_unique_hash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_ck_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_ck_real_delete
func F__ma_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_underflow_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_underflow_2
func F_underflow_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ma_ft_add github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ft_add
func F__ma_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ft_del
func F__ma_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ck_write
func F__ma_ck_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_split_page github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_split_page
func F__ma_split_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ma_log_split github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_log_split
func F__ma_log_split(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ma_log_change github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_log_change
func F__ma_log_change(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_rtree_real_delete
func F_maria_rtree_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_write_clr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_clr
func F__ma_write_clr(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_log_prefix github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_log_prefix
func F__ma_log_prefix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_log_add github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_log_add
func F__ma_log_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_delete_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_delete_head_or_tail
func F_delete_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_free_full_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_free_full_pages
func F_free_full_pages(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_read_long_data2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_read_long_data2
func F_read_long_data2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_apply_redo_insert_row_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_apply_redo_insert_row_head_or_tail
func F__ma_apply_redo_insert_row_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_translog_scanner_init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_scanner_init
func F_translog_scanner_init(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_get_next_chunk github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_get_next_chunk
func F_translog_get_next_chunk(m *base.Module, l0 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_read_record_header_from_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_read_record_header_from_buffer
func F_translog_read_record_header_from_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_check_skipped_lsn github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_check_skipped_lsn
func F_check_skipped_lsn(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_maria_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_create
func F_maria_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ma_update_state_lsns github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_update_state_lsns
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed
func F__ma_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_changed_now github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed_now
func F__ma_mark_file_changed_now(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_ma_encrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ma_encrypt
func F_ma_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32

//go:linkname F_maria_open github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_open
func F_maria_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_open_datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_open_datafile
func F__ma_open_datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_state_info_write_sub
func F__ma_state_info_write_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_set_data_pagecache_callbacks github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_set_data_pagecache_callbacks
func F__ma_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pack
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_update_dynamic_record_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_update_dynamic_record_2
func F_update_dynamic_record_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ma_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_get_block_info
func F__ma_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_rec_unpack github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_rec_unpack
func F__ma_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ma_checkpoint_end github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ma_checkpoint_end
func F_ma_checkpoint_end(m *base.Module)

//go:linkname F_maria_delete_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_delete_table
func F_maria_delete_table(m *base.Module, l0 int32) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ma_reenable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_reenable_logging_for_table
func F__ma_reenable_logging_for_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F_merge_buffers_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_merge_buffers_2
func F_merge_buffers_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_initialize_variables_for_repair github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_initialize_variables_for_repair
func F_initialize_variables_for_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_maria_filecopy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_filecopy
func F_maria_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_maria_write_data_suffix github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_write_data_suffix
func F_maria_write_data_suffix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_sort_ft_buf_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_sort_ft_buf_flush
func F__ma_sort_ft_buf_flush(m *base.Module, l0 int32) int32

//go:linkname F__ma_flush_pending_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_flush_pending_blocks
func F__ma_flush_pending_blocks(m *base.Module, l0 int32) int32

//go:linkname F__ma_report_progress github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_report_progress
func F__ma_report_progress(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_check_print_warning
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt
func F__ZN8ha_maria8zerofillEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12maria_commitP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12maria_commitP3THDb
func F__ZL12maria_commitP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPcLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPcLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPcLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_
func F__ZNSt3__26__sortIRNS_6__lessIyyEEPyEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_rw_pr_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_rw_pr_destroy
func F_rw_pr_destroy(m *base.Module, l0 int32)

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__Z15set_current_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15set_current_thdP3THD
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN6StringD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6StringD2Ev
func F__ZN6StringD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Sql_condition_itemsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sql_condition_itemsD2Ev
func F__ZN19Sql_condition_itemsD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z14next_thread_idv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14next_thread_idv
func F__Z14next_thread_idv(m *base.Module) int64

//go:linkname F_unireg_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unireg_clear
func F_unireg_clear(m *base.Module, l0 int32)

//go:linkname F__ZL8clean_upbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL8clean_upbb
func F__ZL8clean_upbb(m *base.Module, l0 int32)

//go:linkname F__ZL21emb_read_query_resultP8st_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21emb_read_query_resultP8st_mysql
func F__ZL21emb_read_query_resultP8st_mysql(m *base.Module, l0 int32) int32

//go:linkname F__ZL20emb_advanced_commandP8st_mysql19enum_server_commandPKhmS3_mcP13st_mysql_stmt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20emb_advanced_commandP8st_mysql19enum_server_commandPKhmS3_mcP13st_mysql_stmt
func F__ZL20emb_advanced_commandP8st_mysql19enum_server_commandPKhmS3_mcP13st_mysql_stmt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL25create_dir_path_if_neededPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25create_dir_path_if_neededPKc
func F__ZL25create_dir_path_if_neededPKc(m *base.Module, l0 int32) int32

//go:linkname F__ZL32init_default_storage_engine_implPKcS0_PP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL32init_default_storage_engine_implPKcS0_PP13st_plugin_int
func F__ZL32init_default_storage_engine_implPKcS0_PP13st_plugin_int(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_poll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_poll
func F_poll(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_setsockopt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_setsockopt
func F_setsockopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_getnameinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_getnameinfo
func F_getnameinfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_vio_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_vio_timeout
func F_vio_timeout(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_system_gmt_sec github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_system_gmt_sec
func F_my_system_gmt_sec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_init_client_errs github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_client_errs
func F_init_client_errs(m *base.Module)

//go:linkname F_getsockname github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getsockname
func F_getsockname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_client_plugin_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_client_plugin_init
func F_mysql_client_plugin_init(m *base.Module) int32

//go:linkname F_mysql_client_plugin_deinit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_client_plugin_deinit
func F_mysql_client_plugin_deinit(m *base.Module)

//go:linkname F__Z10read_textsPKcS0_PPPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z10read_textsPKcS0_PPPS0_
func F__Z10read_textsPKcS0_PPPS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_double2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_double2decimal
func F_double2decimal(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_bin2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_bin2decimal
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_decimal_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_decimal_bin_size
func F_decimal_bin_size(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_do_add github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_do_add
func F_do_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Field24check_assignability_fromEPK12Type_handlerb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field24check_assignability_fromEPK12Type_handlerb
func F__ZNK5Field24check_assignability_fromEPK12Type_handlerb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_
func F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK5Field8set_noteEji github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK5Field8set_noteEji
func F__ZNK5Field8set_noteEji(m *base.Module, l0 int32)

//go:linkname F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Temporal9Warn_pushD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal9Warn_pushD2Ev
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition
func F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Field_int17val_str_from_longEP6Stringjil github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Field_int17val_str_from_longEP6Stringjil
func F__ZN9Field_int17val_str_from_longEP6Stringjil(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi
func F__ZN15Field_timestamp23store_TIME_with_warningEP3THDPK8DatetimePK7ErrConvi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Field_string12type_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12Field_string12type_handlerEv
func F__ZNK12Field_string12type_handlerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj
func F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item
func F__ZNK13Field_longstr37cmp_to_string_with_stricter_collationEPK14Item_bool_funcPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10Field_blob10get_lengthEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Field_blob10get_lengthEPKhj
func F__ZNK10Field_blob10get_lengthEPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t
func F__ZN17Column_definition14set_attributesEP3THDRK17Lex_field_type_st24column_definition_type_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info
func F__Z16check_expressionP19Virtual_column_infoRK16Lex_ident_column19enum_vcol_info_typeP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Column_definition5checkEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition5checkEP3THD
func F__ZN17Column_definition5checkEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj
func F__ZNK28Column_definition_attributes10make_fieldEP11TABLE_SHAREP11st_mem_rootPK11Record_addrPK12Type_handlerPK25st_mysql_const_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK17Column_definition18check_vcol_for_keyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK17Column_definition18check_vcol_for_keyEP3THD
func F__ZNK17Column_definition18check_vcol_for_keyEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Send_fieldC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Send_fieldC2EP3THDP4Item
func F__ZN10Send_fieldC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Field27save_in_field_default_valueEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field27save_in_field_default_valueEb
func F__ZN5Field27save_in_field_default_valueEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field26register_field_in_read_mapEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field26register_field_in_read_mapEv
func F__ZN5Field26register_field_in_read_mapEv(m *base.Module, l0 int32)

//go:linkname F__ZN5Field22val_lex_string_strmakeEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5Field22val_lex_string_strmakeEP11st_mem_root
func F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5Field20print_key_part_valueEP6StringPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field20print_key_part_valueEP6StringPKhj
func F__ZN5Field20print_key_part_valueEP6StringPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Copy_field3setEP5FieldS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Copy_field3setEP5FieldS1_b
func F__ZN10Copy_field3setEP5FieldS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__tr_flush_block github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__tr_flush_block
func F__tr_flush_block(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_deflateReset github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_deflateReset
func F_deflateReset(m *base.Module, l0 int32) int32

//go:linkname F_deflate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_deflate
func F_deflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj
func F__ZN15Filesort_buffer11sort_bufferEPK10Sort_paramj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition13read_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition13read_par_fileEPKc
func F__ZN12ha_partition13read_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partitionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partitionD2Ev
func F__ZN12ha_partitionD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition29destroy_record_priority_queueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition29destroy_record_priority_queueEv
func F__ZN12ha_partition29destroy_record_priority_queueEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition19get_def_part_engineEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition19get_def_part_engineEPKc
func F__ZN12ha_partition19get_def_part_engineEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton
func F__ZN12ha_partition18setup_engine_arrayEP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition19create_handler_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition19create_handler_fileEPKc
func F__ZN12ha_partition19create_handler_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition20check_misplaced_rowsEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition20check_misplaced_rowsEjb
func F__ZN12ha_partition20check_misplaced_rowsEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z
func F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN12ha_partition20open_read_partitionsEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition20open_read_partitionsEPcm
func F__ZN12ha_partition20open_read_partitionsEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition24calculate_key_hash_valueEPP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition24calculate_key_hash_valueEPP5Field
func F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m *base.Module, l0 int32) int64

//go:linkname F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb
func F__ZN19Storage_engine_name33resolve_storage_engine_with_errorEP3THDPP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z10ha_recoverP7st_hashP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z10ha_recoverP7st_hashP11st_mem_root
func F__Z10ha_recoverP7st_hashP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK7handler6ha_thdEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7handler6ha_thdEv
func F__ZNK7handler6ha_thdEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler16ha_external_lockEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler16ha_external_lockEP3THDi
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler15ha_keyread_timeEjmyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_keyread_timeEjmyy
func F__ZN7handler15ha_keyread_timeEjmyy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64)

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

//go:linkname F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler13ha_index_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler13ha_index_nextEPh
func F__ZN7handler13ha_index_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_index_prevEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_index_prevEPh
func F__ZN7handler13ha_index_prevEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler14ha_index_firstEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler14ha_index_firstEPh
func F__ZN7handler14ha_index_firstEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler22ha_rnd_init_with_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler22ha_rnd_init_with_errorEb
func F__ZN7handler22ha_rnd_init_with_errorEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt
func F__ZN7handler8ha_checkEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt
func F__ZN7handler9ha_repairEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11ha_truncateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler11ha_truncateEv
func F__ZN7handler11ha_truncateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt
func F__ZN7handler11ha_optimizeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt
func F__ZN7handler10ha_analyzeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15st_ha_check_opt4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15st_ha_check_opt4initEv
func F__ZN15st_ha_check_opt4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler18prepare_for_modifyEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18prepare_for_modifyEbb
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_delete_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler13ha_delete_rowEPKh
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15inc_host_errorsPKcP11Host_errors github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15inc_host_errorsPKcP11Host_errors
func F__Z15inc_host_errorsPKcP11Host_errors(m *base.Module, l0 int32, l1 int32)

//go:linkname F_read_repeat_counts github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_read_repeat_counts
func F_read_repeat_counts(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_pcre2_match_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pcre2_match_8
func F_pcre2_match_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_init_dynamic_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_init_dynamic_string
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_dynstr_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dynstr_realloc
func F_dynstr_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynamic_column_get_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_dynamic_column_get_value
func F_dynamic_column_get_value(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL12cmp_row_typeP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL12cmp_row_typeP4ItemS0_
func F__ZL12cmp_row_typeP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Arg_comparatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Arg_comparatorD2Ev
func F__ZN14Arg_comparatorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Item_cache_strC2EP3THDPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Item_cache_strC2EP3THDPK4Item
func F__ZN14Item_cache_strC2EP3THDPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string
func F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi
func F__ZNK21Regexp_processor_pcre14pcre_exec_warnEi(m *base.Module, l0 int32)

//go:linkname F__ZN10Item_equalC2EP3THDPK12Type_handlerP4ItemS6_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_equalC2EP3THDPK12Type_handlerP4ItemS6_b
func F__ZN10Item_equalC2EP3THDPK12Type_handlerP4ItemS6_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Item_equalC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_equalC2EP3THDPS_
func F__ZN10Item_equalC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Item_equal8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_equal8containsEP5Field
func F__ZN10Item_equal8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_equal5mergeEP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_equal5mergeEP3THDPS_
func F__ZN10Item_equal5mergeEP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item19val_string_from_intEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item19val_string_from_intEP6String
func F__ZN4Item19val_string_from_intEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item21val_decimal_from_realEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item21val_decimal_from_realEP10my_decimal
func F__ZN4Item21val_decimal_from_realEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19field_table_or_nullEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4Item19field_table_or_nullEv
func F__ZN4Item19field_table_or_nullEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item24check_well_formed_resultEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item24check_well_formed_resultEP6Stringb
func F__ZN4Item24check_well_formed_resultEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t
func F__ZN4Item17get_date_from_intEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_
func F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext
func F__ZNK12Item_splocal12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK16Item_func_or_sum9deep_copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK16Item_func_or_sum9deep_copyEP3THD
func F__ZNK16Item_func_or_sum9deep_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Item_sp12execute_implEP3THDPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Item_sp12execute_implEP3THDPP4Itemj
func F__ZN7Item_sp12execute_implEP3THDPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextRK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Item_field7val_strEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_field7val_strEP6String
func F__ZN10Item_field7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_uintC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_uintC2EP3THDPKcm
func F__ZN9Item_uintC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_decimalC2EP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_decimalC2EP3THDPKcmPK15charset_info_st
func F__ZN12Item_decimalC2EP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param14assign_defaultEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_param14assign_defaultEP5Field
func F__ZN10Item_param14assign_defaultEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18make_default_fieldP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18make_default_fieldP3THDP5Field
func F__ZL18make_default_fieldP3THDP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes
func F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10Item_param19value_query_val_strEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Item_param19value_query_val_strEP3THDP6String
func F__ZNK10Item_param19value_query_val_strEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root
func F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj
func F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4Item17save_int_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item17save_int_in_fieldEP5Fieldb
func F__ZN4Item17save_int_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_floatC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_floatC2EP3THDPKcm
func F__ZN10Item_floatC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_bin_stringC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Item_bin_stringC2EP3THDPKcm
func F__ZN15Item_bin_stringC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_join_operator_plus17make_as_item_listEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_join_operator_plus17make_as_item_listEP3THD
func F__ZN23Item_join_operator_plus17make_as_item_listEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item19check_pushable_condEMS_FbPhES0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4Item19check_pushable_condEMS_FbPhES0_
func F__ZN4Item19check_pushable_condEMS_FbPhES0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4Item19build_pushable_condEP3THDMS_FbPhES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item19build_pushable_condEP3THDMS_FbPhES2_
func F__ZN4Item19build_pushable_condEP3THDMS_FbPhES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Item_ref10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Item_ref10fix_fieldsEP3THDPP4Item
func F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler
func F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Item_cache_temporal12store_packedExP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporal12store_packedExP4Item
func F__ZN19Item_cache_temporal12store_packedExP4Item(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F___tan github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___tan
func F___tan(m *base.Module, l0 float64, l1 float64, l2 int32) float64

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_argsC2EP3THDPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_argsC2EP3THDPKS_
func F__ZN9Item_argsC2EP3THDPKS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_strEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK9Item_func35check_argument_types_can_return_strEjj
func F__ZNK9Item_func35check_argument_types_can_return_strEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_
func F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_func5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_func5printEP6String15enum_query_type
func F__ZN9Item_func5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type
func F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj
func F__ZN16Item_hybrid_func14fix_attributesEPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv
func F__ZN27Item_func_hybrid_field_type30val_int_from_hex_hybrid_str_opEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st
func F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN22Item_func_set_user_var6updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Item_func_set_user_var6updateEv
func F__ZN22Item_func_set_user_var6updateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item
func F__ZN22Item_func_get_user_var9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD
func F__ZN20Item_func_last_value20evaluate_sideeffectsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK13ErrConvDQName11lex_cstringEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK13ErrConvDQName11lex_cstringEv
func F__ZNK13ErrConvDQName11lex_cstringEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd
func F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32

//go:linkname F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb
func F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32

//go:linkname F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE
func F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

//go:linkname F__ZNSt3__215__throw_failureB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__throw_failureB8ne200100EPKc
func F__ZNSt3__215__throw_failureB8ne200100EPKc(m *base.Module)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base4initEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base4initEPv
func F__ZNSt3__28ios_base4initEPv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__28ios_base34__set_failbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__28ios_base34__set_failbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base34__set_failbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F___strftime_l github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___strftime_l
func F___strftime_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wmemcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wmemcpy
func F_wmemcpy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_casemap github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_casemap
func F_casemap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_get_floating_pointIfEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj
func F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float32

//go:linkname F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj
func F__ZNSt3__215__num_get_floatB8ne200100IdEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_
func F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_
func F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw
func F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE
func F__ZNSt3__29__num_putIcE21__widen_and_group_intEPcS2_S2_S2_RS2_S3_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IcNS_11char_traitsIcEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz
func F__ZNSt3__219__libcpp_asprintf_lEPPcP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEcT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEcT_PKc
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) int32

//go:linkname F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE
func F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_
func F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7collateIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7collateIwEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__imp7installINS_7collateIwEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7collateIwEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_5ctypeIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_5ctypeIwEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIwc11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDsc11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDsDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_7codecvtIDiDu11__mbstate_tEEEEvPT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8numpunctIcEEEEvPT_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__26locale5__imp7installINS_8time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__imp7installINS_8time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_
func F__ZNSt3__26locale5__imp7installINS_8time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEEEEEvPT_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i
func F__ZNSt3__212_GLOBAL__N_110build_nameERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEES8_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26locale5__impC2ERKS1_S3_i github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__impC2ERKS1_S3_i
func F__ZNSt3__26locale5__impC2ERKS1_S3_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26locale5__impC2ERKS1_PNS0_5facetEl github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__impC2ERKS1_PNS0_5facetEl
func F__ZNSt3__26locale5__impC2ERKS1_PNS0_5facetEl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26locale5__impD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26locale5__impD2Ev
func F__ZNSt3__26locale5__impD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC2Ev
func F__ZNSt3__26localeC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeC1ERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26localeC1ERKS0_
func F__ZNSt3__26localeC1ERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNKSt3__26locale9has_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9has_facetERNS0_2idE
func F__ZNKSt3__26locale9has_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__214collate_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__214collate_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__214collate_bynameIwED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__214collate_bynameIwED2Ev
func F__ZNSt3__214collate_bynameIwED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__212ctype_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__222__libcpp_unique_localeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__222__libcpp_unique_localeD2Ev
func F__ZNSt3__222__libcpp_unique_localeD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__215numpunct_bynameIcEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct
func F__ZNSt3__2L31checked_string_to_wchar_convertERwPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__215numpunct_bynameIwEC1ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100IPwPNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SC_SB_SB_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__scan_keywordB8ne200100IPwPNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SC_SB_SB_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100IPwPNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SC_SB_SB_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__210__time_putD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__210__time_putD2Ev
func F__ZNSt3__210__time_putD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_
func F__ZNSt3__2L10__init_patIwEEvRNS_10money_base7patternERNS_12basic_stringIT_NS_11char_traitsIS5_EENS_9allocatorIS5_EEEEbcccS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_
func F__ZN16Item_func_concat12append_valueEP3THDP6StringPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Item_func_replace16val_str_internalEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_func_replace16val_str_internalEP6Stringb
func F__ZN17Item_func_replace16val_str_internalEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE
func F__ZN18Item_func_password5allocEP3THDPKcmNS_6PW_AlgE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_func_user10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Item_func_user10fix_fieldsEP3THDPP4Item
func F__ZN14Item_func_user10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE
func F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8Item_sumC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Item_sumC2EP3THDR4ListI4ItemE
func F__ZN8Item_sumC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE
func F__ZN8Item_sum14set_aggregatorEP3THDN10Aggregator15Aggregator_typeE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler
func F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_
func F__ZN22Item_func_group_concatC2EP3THDP23Name_resolution_contextbP4ListI4ItemERK10SQL_I_ListI8st_orderEP6StringbPS5_SF_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root
func F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_collectC2EP3THDbP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_collectC2EP3THDbP4Item
func F__ZN17Item_func_collectC2EP3THDbP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Item_char_typecast22fix_length_and_dec_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_char_typecast22fix_length_and_dec_strEv
func F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m *base.Module, l0 int32)

//go:linkname F__ZN18Item_timestampfunc11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_timestampfunc11to_datetimeEP3THD
func F__ZN18Item_timestampfunc11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_
func F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER3IS1_NS1_8FractionENS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS3_34pDVCLU_signature_Opt_Fraction_bodyENS3_24pDV_Opt_Postfix_currencyEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_
func F__ZN16Parser_templates4AND2I6ParserNS1_22Fraction_pDV_signatureENS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsENS1_13Fraction_bodyEEENS1_18Fractional_elementELN9Tokenizer7TokenIDE0ELm0EEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_
func F__ZN16Parser_templates3OPTI6ParserNS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS2_IS1_NS3_IS1_S5_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES9_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS0_IS1_NS2_IS1_NS_13OR_CONTAINER3IS1_SA_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSA_34pDVCLU_signature_Opt_Fraction_bodyENSA_24pDV_Opt_Postfix_currencyEEEEEEESR_EENS0_IS1_NS_11TokenParserIS1_LSI_265EEEEEEESX_EEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4OR2CI6ParserNS_10CONTAINER1IS1_NS1_16Approximate_tailENS1_11ApproximateEEENS_4AND2IS1_NS1_14Zeros_or_ninesENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER2IS1_S3_NS1_12Decimal_tailENS1_4EEEEEEENS6_IS1_NS0_IS1_NS9_IS1_SA_NS1_7IntegerENS1_8FractionEEENS6_IS1_NS_4LISTIS1_NS2_IS1_NS1_6DigitsESD_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS8_IS1_NS6_IS1_NS1_22Fraction_pDV_signatureENSG_IS1_NS2_IS1_SH_NS1_13Fraction_bodyEEENS1_18Fractional_elementELSL_0ELm0EEEEEEEEENSE_3pDVEEENS8_IS1_NS_11TokenParserIS1_LSL_265EEEEEEESZ_EEEEEESV_EC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Parser_templates4OR2CI6ParserNS_10CONTAINER1IS1_NS1_16Approximate_tailENS1_11ApproximateEEENS_4AND2IS1_NS1_14Zeros_or_ninesENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER2IS1_S3_NS1_12Decimal_tailENS1_4EEEEEEENS6_IS1_NS0_IS1_NS9_IS1_SA_NS1_7IntegerENS1_8FractionEEENS6_IS1_NS_4LISTIS1_NS2_IS1_NS1_6DigitsESD_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS8_IS1_NS6_IS1_NS1_22Fraction_pDV_signatureENSG_IS1_NS2_IS1_SH_NS1_13Fraction_bodyEEENS1_18Fractional_elementELSL_0ELm0EEEEEEEEENSE_3pDVEEENS8_IS1_NS_11TokenParserIS1_LSL_265EEEEEEESZ_EEEEEESV_EC2EPS1_
func F__ZN16Parser_templates4OR2CI6ParserNS_10CONTAINER1IS1_NS1_16Approximate_tailENS1_11ApproximateEEENS_4AND2IS1_NS1_14Zeros_or_ninesENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER2IS1_S3_NS1_12Decimal_tailENS1_4EEEEEEENS6_IS1_NS0_IS1_NS9_IS1_SA_NS1_7IntegerENS1_8FractionEEENS6_IS1_NS_4LISTIS1_NS2_IS1_NS1_6DigitsESD_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS8_IS1_NS6_IS1_NS1_22Fraction_pDV_signatureENSG_IS1_NS2_IS1_SH_NS1_13Fraction_bodyEEENS1_18Fractional_elementELSL_0ELm0EEEEEEEEENSE_3pDVEEENS8_IS1_NS_11TokenParserIS1_LSL_265EEEEEEESZ_EEEEEESV_EC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_normalize github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_normalize
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_
func F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi
func F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Item_func_json_contains_pathD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN28Item_func_json_contains_pathD2Ev
func F__ZN28Item_func_json_contains_pathD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_
func F__ZL16parse_one_or_allPK9Item_funcP4ItemPbbS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17append_json_valueP6StringP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17append_json_valueP6StringP4ItemS0_
func F__ZL17append_json_valueP6StringP4ItemS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17check_unique_keysP16st_json_engine_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17check_unique_keysP16st_json_engine_t
func F__ZL17check_unique_keysP16st_json_engine_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN23Item_func_json_containsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_json_containsD2Ev
func F__ZN23Item_func_json_containsD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z15key_cmp_if_sameP5TABLEPKhjj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15key_cmp_if_sameP5TABLEPKhjj
func F__Z15key_cmp_if_sameP5TABLEPKhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Global_read_lock21lock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Global_read_lock21lock_global_read_lockEP3THD
func F__ZN16Global_read_lock21lock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Global_read_lock23unlock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Global_read_lock23unlock_global_read_lockEP3THD
func F__ZN16Global_read_lock23unlock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21make_default_log_namePPcPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21make_default_log_namePPcPKcb
func F__Z21make_default_log_namePPcPKcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type
func F__ZN9MYSQL_LOG4openEPKc13enum_log_typeS1_m10cache_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9MYSQL_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9MYSQL_LOG5closeEj
func F__ZN9MYSQL_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN6LOGGER12set_handlersEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6LOGGER12set_handlersEyy
func F__ZN6LOGGER12set_handlersEyy(m *base.Module, l0 int64, l1 int64)

//go:linkname F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache
func F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr
func F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13MYSQL_BIN_LOG5closeEj
func F__ZN13MYSQL_BIN_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb
func F__ZN13MYSQL_BIN_LOG4openEPKcS1_m10cache_typembbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN16Rotate_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Rotate_log_eventD2Ev
func F__ZN16Rotate_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory
func F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z24load_global_binlog_stateP21rpl_binlog_state_base github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24load_global_binlog_stateP21rpl_binlog_state_base
func F__Z24load_global_binlog_stateP21rpl_binlog_state_base(m *base.Module)

//go:linkname F__Z17general_log_printP3THD19enum_server_commandPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17general_log_printP3THD19enum_server_commandPKcz
func F__Z17general_log_printP3THD19enum_server_commandPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg
func F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Incident_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Incident_log_eventD2Ev
func F__ZN18Incident_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type
func F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer
func F__ZN14Rows_log_event24write_data_body_metadataEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_my_net_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_net_init
func F_my_net_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_net_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_net_flush
func F_net_flush(m *base.Module, l0 int32) int32

//go:linkname F_net_real_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_net_real_write
func F_net_real_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7SEL_ARG13store_min_maxEP8KEY_PARTjPPhjS3_jPiS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7SEL_ARG13store_min_maxEP8KEY_PARTjPPhjS3_jPiS4_
func F__ZN7SEL_ARG13store_min_maxEP8KEY_PARTjPPhjS3_jPiS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_max_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM
func F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb
func F__ZN18QUICK_RANGE_SELECTC2EP3THDP5TABLEjbP11st_mem_rootPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string
func F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZL14print_keypartsP3THDP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL14print_keypartsP3THDP6st_keyj
func F__ZL14print_keypartsP3THDP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info
func F__ZL36records_in_index_intersect_extensionP31st_partial_index_intersect_infoP18st_index_scan_info(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZL35find_index_intersect_best_extensionP3THDP31st_partial_index_intersect_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL35find_index_intersect_best_extensionP3THDP31st_partial_index_intersect_info
func F__ZL35find_index_intersect_best_extensionP3THDP31st_partial_index_intersect_info(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Json_writer_object3addIivEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Json_writer_object3addIivEERS_PKcT_
func F__ZN18Json_writer_object3addIivEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcP4Item
func F__ZN18Json_writer_object3addEPKcP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22store_key_image_to_recP5FieldPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22store_key_image_to_recP5FieldPhj
func F__Z22store_key_image_to_recP5FieldPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16prune_partitionsP3THDP5TABLEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16prune_partitionsP3THDP5TABLEP4Item
func F__Z16prune_partitionsP3THDP5TABLEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi
func F__ZL20store_selargs_to_recP19st_part_prune_paramPP7SEL_ARGi(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root
func F__Z16get_quick_selectP5PARAMjP7SEL_ARGjjP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM
func F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb
func F__ZN5Field15get_mm_leaf_intEP15RANGE_OPT_PARAMP8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL13matching_condbP12st_table_refP6st_keyP16st_key_part_infoP4ItemPjS7_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL13matching_condbP12st_table_refP6st_keyP16st_key_part_infoP4ItemPjS7_S7_
func F__ZL13matching_condbP12st_table_refP6st_keyP16st_key_part_infoP4ItemPjS7_S7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL15maxmin_in_rangebP5FieldP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15maxmin_in_rangebP5FieldP4Item
func F__ZL15maxmin_in_rangebP5FieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL31collect_indexed_vcols_for_tableP5TABLEP4ListI5FieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL31collect_indexed_vcols_for_tableP5TABLEP4ListI5FieldE
func F__ZL31collect_indexed_vcols_for_tableP5TABLEP4ListI5FieldE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24subst_vcols_in_join_listP18Vcol_subst_contextP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24subst_vcols_in_join_listP18Vcol_subst_contextP4ListI10TABLE_LISTE
func F__ZL24subst_vcols_in_join_listP18Vcol_subst_contextP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb
func F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8Protocol13end_statementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol13end_statementEv
func F__ZN8Protocol13end_statementEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE
func F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15rr_handle_errorP11READ_RECORDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15rr_handle_errorP11READ_RECORDi
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z19sys_var_add_optionsP16st_dynamic_arrayi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19sys_var_add_optionsP16st_dynamic_arrayi
func F__Z19sys_var_add_optionsP16st_dynamic_arrayi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sys_var5checkEP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sys_var5checkEP3THDP7set_var
func F__ZN7sys_var5checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64

//go:linkname F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh
func F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20throw_bounds_warningP3THDPKcS2_
func F__Z20throw_bounds_warningP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string
func F__Z23get_old_charset_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb
func F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item
func F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19resolve_engine_listP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19resolve_engine_listP3THDPKcmbb
func F__Z19resolve_engine_listP3THDPKcmbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Gis_read_stream13set_error_msgEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15Gis_read_stream13set_error_msgEPKc
func F__ZN15Gis_read_stream13set_error_msgEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb
func F__ZN8Geometry15create_from_wktEP15Geometry_bufferP15Gis_read_streamP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Geometry7as_jsonEP6StringjPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry7as_jsonEP6StringjPPKc
func F__ZN8Geometry7as_jsonEP6StringjPPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String
func F__ZN9Gis_point13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17append_json_pointP6StringjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17append_json_pointP6StringjPKc
func F__ZL17append_json_pointP6StringjPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64)

//go:linkname F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String
func F__ZN15Gis_line_string14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Gis_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Gis_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String
func F__ZN11Gis_polygon13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_
func F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sp_cache_insertPP8sp_cacheP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sp_cache_insertPP8sp_cacheP7sp_head
func F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15sp_cache_removePP8sp_cachePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15sp_cache_removePP8sp_cachePP7sp_head
func F__Z15sp_cache_removePP8sp_cachePP7sp_head(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE
func F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head
func F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name
func F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head
func F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name
func F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK19Sroutine_hash_entry16sp_cache_routineEP3THDPP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK19Sroutine_hash_entry16sp_cache_routineEP3THDPP7sp_head
func F__ZNK19Sroutine_hash_entry16sp_cache_routineEP3THDPP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item
func F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path
func F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F__ZN7sp_headD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_headD2Ev
func F__ZN7sp_headD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head14set_body_startEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head14set_body_startEP3THDPKc
func F__ZN7sp_head14set_body_startEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head7executeEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7executeEP3THDb
func F__ZN7sp_head7executeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head26is_not_allowed_in_functionEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head26is_not_allowed_in_functionEPKc
func F__ZN7sp_head26is_not_allowed_in_functionEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local
func F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label
func F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9backpatchEP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head9backpatchEP8sp_label
func F__ZN7sp_head9backpatchEP8sp_label(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head21check_unresolved_gotoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head21check_unresolved_gotoEv
func F__ZN7sp_head21check_unresolved_gotoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta
func F__ZN7sp_head18new_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head17do_cont_backpatchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7sp_head17do_cont_backpatchEv
func F__ZN7sp_head17do_cont_backpatchEv(m *base.Module, l0 int32)

//go:linkname F__ZN7sp_head16add_to_free_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head16add_to_free_listEP3THDP4Item
func F__ZN7sp_head16add_to_free_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label
func F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string
func F__ZN7sp_head18set_local_variableEP3THDP11sp_pcontextPK19Sp_rcontext_handlerP11sp_variableP4ItemP3LEXbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex
func F__ZN7sp_head26add_set_cursor_placeholderEP3THDP11sp_pcontextRK15sp_rcontext_refjP17sp_assignment_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_
func F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_
func F__ZN7sp_head25spvar_fill_type_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_
func F__ZN7sp_head34spvar_fill_table_rowtype_referenceEP3THDP11sp_variableRK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv
func F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string
func F__ZNK7sp_head30check_package_routine_end_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE
func F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E
func F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string
func F__ZNK11sp_pcontext37find_declared_or_predefined_conditionEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb
func F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE
func F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10sp_pcursor28check_param_count_with_errorEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10sp_pcursor28check_param_count_with_errorEj
func F__ZNK10sp_pcursor28check_param_count_with_errorEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref
func F__ZN19Sp_rcontext_handler24get_open_cursor_or_errorEP3THDRK15sp_rcontext_ref(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontextD2Ev
func F__ZN11sp_rcontextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list
func F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition
func F__ZN19Row_definition_list11append_uniqEP11st_mem_rootP16Spvar_definition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Row_definition_list17resolve_type_refsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Row_definition_list17resolve_type_refsEP3THD
func F__ZN19Row_definition_list17resolve_type_refsEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9sp_cursor5closeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9sp_cursor5closeEP3THD
func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item
func F__ZN11sp_rcontext22set_variable_row_fieldEP3THDjjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item
func F__ZN11sp_rcontext35set_variable_composite_field_by_keyEP3THDjRK25st_mysql_const_lex_stringS4_PP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9sp_cursor4openEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9sp_cursor4openEP3THDb
func F__ZN9sp_cursor4openEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT
func F__ZL12do_auth_onceP3THDPK25st_mysql_const_lex_stringP9MPVIO_EXT(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi
func F__Z26find_table_for_mdl_upgradeP3THDPKcS2_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE
func F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Locked_tables_list13reopen_tablesEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list13reopen_tablesEP3THDb
func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function
func F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18close_thread_tableP3THDPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18close_thread_tableP3THDPP5TABLE
func F__Z18close_thread_tableP3THDPP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context
func F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21unique_table_callbackP3THDP10TABLE_LISTS2_jP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21unique_table_callbackP3THDP10TABLE_LISTS2_jP13st_select_lex
func F__Z21unique_table_callbackP3THDP10TABLE_LISTS2_jP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST
func F__ZN18Open_table_context22request_backoff_actionENS_22enum_open_table_actionEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE
func F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Open_table_context24recover_from_failed_openEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Open_table_context24recover_from_failed_openEv
func F__ZN18Open_table_context24recover_from_failed_openEv(m *base.Module, l0 int32) int32

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb
func F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy
func F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z22setup_returning_fieldsP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22setup_returning_fieldsP3THDP10TABLE_LIST
func F__Z22setup_returning_fieldsP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb
func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z13setup_ftfuncsP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13setup_ftfuncsP13st_select_lex
func F__Z13setup_ftfuncsP13st_select_lex(m *base.Module, l0 int32) int32

//go:linkname F__Z18close_mysql_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18close_mysql_tablesP3THD
func F__Z18close_mysql_tablesP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache16invalidate_tableEP3THDPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache16invalidate_tableEP3THDPhm
func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache6resizeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache6resizeEm
func F__ZN11Query_cache6resizeEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Query_cache21send_result_to_clientEP3THDPcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache21send_result_to_clientEP3THDPcj
func F__ZN11Query_cache21send_result_to_clientEP3THDPcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex
func F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Item_subselectD2Ev
func F__ZN14Item_subselectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Item_exists_subselectC2EP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN21Item_exists_subselectC2EP3THDP13st_select_lex
func F__ZN21Item_exists_subselectC2EP3THDP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex
func F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_sum_minC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_sum_minC2EP3THDP4Item
func F__ZN12Item_sum_minC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_sum_maxC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_sum_maxC2EP3THDP4Item
func F__ZN12Item_sum_maxC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_func_isnullC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Item_func_isnullC2EP3THDP4Item
func F__ZN16Item_func_isnullC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_rowC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Item_rowC2EP3THDR4ListI4ItemE
func F__ZN8Item_rowC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object17add_select_numberEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object17add_select_numberEj
func F__ZN18Json_writer_object17add_select_numberEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Item_func_isnotnullC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Item_func_isnotnullC2EP3THDP4Item
func F__ZN19Item_func_isnotnullC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result
func F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ZN15TMP_TABLE_PARAMD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15TMP_TABLE_PARAMD2Ev
func F__ZN15TMP_TABLE_PARAMD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh
func F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Foreign_key8validateER4ListI12Create_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Foreign_key8validateER4ListI12Create_fieldE
func F__ZN11Foreign_key8validateER4ListI12Create_fieldE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THDC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THDC2Eybb
func F__ZN3THDC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_make_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_make_lex_string
func F_thd_make_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_thd_memdup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_thd_memdup
func F_thd_memdup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK3THD25type_handler_for_datetimeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK3THD25type_handler_for_datetimeEv
func F__ZNK3THD25type_handler_for_datetimeEv(m *base.Module) int32

//go:linkname F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX
func F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD16init_for_queriesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD16init_for_queriesEv
func F__ZN3THD16init_for_queriesEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD6set_dbEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD6set_dbEPK25st_mysql_const_lex_string
func F__ZN3THD6set_dbEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THDD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THDD2Ev
func F__ZN3THDD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN3THD27make_string_literal_charsetERK27Lex_string_with_metadata_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD27make_string_literal_charsetERK27Lex_string_with_metadata_stPK15charset_info_st
func F__ZN3THD27make_string_literal_charsetERK27Lex_string_with_metadata_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD21give_protection_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD21give_protection_errorEv
func F__ZN3THD21give_protection_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD17add_changed_tableEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD17add_changed_tableEP5TABLE
func F__ZN3THD17add_changed_tableEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity
func F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN11Query_arena15set_query_arenaEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_arena15set_query_arenaEPS_
func F__ZN11Query_arena15set_query_arenaEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Statement22set_n_backup_statementEPS_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Statement22set_n_backup_statementEPS_S0_
func F__ZN9Statement22set_n_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Statement16push_active_stmtE15active_dml_stmt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Statement16push_active_stmtE15active_dml_stmt
func F__ZN9Statement16push_active_stmtE15active_dml_stmt(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_
func F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD20restore_active_arenaEP11Query_arenaS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20restore_active_arenaEP11Query_arenaS1_
func F__ZN3THD20restore_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD12get_variableERK16sp_rcontext_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD12get_variableERK16sp_rcontext_addr
func F__ZN3THD12get_variableERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_thd_wait_end
func F_thd_wait_end(m *base.Module, l0 int32)

//go:linkname F_print_check_msg github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_print_check_msg
func F_print_check_msg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej
func F__ZN3THD25reset_sub_statement_stateEP19Sub_statement_statej(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state
func F__ZN3THD27restore_sub_statement_stateEP19Sub_statement_state(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev
func F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN23Discrete_intervals_list6appendEyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23Discrete_intervals_list6appendEyyy
func F__ZN23Discrete_intervals_list6appendEyyy(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)

//go:linkname F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string
func F__ZN23Database_qualified_name21copy_sp_name_internalEP11st_mem_rootRK12Lex_ident_dbRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Table_ident9append_toEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11Table_ident9append_toEP3THDP6String
func F__ZNK11Table_ident9append_toEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK22Qualified_column_ident9append_toEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK22Qualified_column_ident9append_toEP3THDP6String
func F__ZNK22Qualified_column_ident9append_toEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11make_stringP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11make_stringP3THDPKcS2_
func F__Z11make_stringP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor
func F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z8cdestroyP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8cdestroyP18Server_side_cursor
func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32)

//go:linkname F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb
func F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb
func F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12multi_deleteD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12multi_deleteD2Ev
func F__ZN12multi_deleteD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z9and_itemsP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9and_itemsP3THDP4ItemS2_
func F__Z9and_itemsP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE
func F__ZL36nullify_outer_context_for_on_clausesR4ListI10TABLE_LISTE(m *base.Module, l0 int32)

//go:linkname F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj
func F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Diagnostics_areaC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Diagnostics_areaC2Eybb
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN16Diagnostics_area16set_error_statusEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area16set_error_statusEj
func F__ZN16Diagnostics_area16set_error_statusEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12Warning_infoC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_infoC2Eybb
func F__ZN12Warning_infoC2Eybb(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN12Warning_infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Warning_infoD2Ev
func F__ZN12Warning_infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm
func F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z17is_sqlstate_validPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17is_sqlstate_validPK25st_mysql_const_lex_string
func F__Z17is_sqlstate_validPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER
func F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_
func F__ZL21mysql_ha_close_childsP3THDP10TABLE_LISTPS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST
func F__Z38check_that_all_fields_are_given_valuesP3THDP5TABLEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy
func F__ZL19check_insert_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bbPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy
func F__ZL19check_update_fieldsP3THDP10TABLE_LISTR4ListI4ItemES6_bPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_
func F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string
func F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17dd_recreate_tableP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17dd_recreate_tableP3THDPKcS2_
func F__Z17dd_recreate_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t
func F__ZN15Grant_privilege25add_column_list_privilegeEP3THDR4ListI13Lex_ident_sysE11privilege_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN3LEX11parse_errorEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX11parse_errorEj
func F__ZN3LEX11parse_errorEj(m *base.Module, l0 int32)

//go:linkname F__ZN3THD11parse_errorEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11parse_errorEjPKc
func F__ZN3THD11parse_errorEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11sp_expr_lex21case_stmt_action_exprEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11sp_expr_lex21case_stmt_action_exprEv
func F__ZN11sp_expr_lex21case_stmt_action_exprEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11sp_expr_lex21case_stmt_action_whenEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_expr_lex21case_stmt_action_whenEb
func F__ZN11sp_expr_lex21case_stmt_action_whenEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX21case_stmt_action_thenEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX21case_stmt_action_thenEv
func F__ZN3LEX21case_stmt_action_thenEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN13st_select_lex16check_parametersEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex16check_parametersEPS_
func F__ZN13st_select_lex16check_parametersEPS_(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z8MYSQLlexP7YYSTYPEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z8MYSQLlexP7YYSTYPEP3THD
func F__Z8MYSQLlexP7YYSTYPEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex12outer_selectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex12outer_selectEv
func F__ZN13st_select_lex12outer_selectEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex10test_limitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex10test_limitEv
func F__ZN13st_select_lex10test_limitEv(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE
func F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD
func F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex17alloc_index_hintsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17alloc_index_hintsEP3THD
func F__ZN13st_select_lex17alloc_index_hintsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex14add_index_hintEP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14add_index_hintEP3THDPKcm
func F__ZN13st_select_lex14add_index_hintEP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex18update_used_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex18update_used_tablesEv
func F__ZN13st_select_lex18update_used_tablesEv(m *base.Module, l0 int32)

//go:linkname F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query
func F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex14handle_derivedEP3LEXj
func F__ZN13st_select_lex14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex16save_leaf_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16save_leaf_tablesEP3THD
func F__ZN13st_select_lex16save_leaf_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX23free_arena_for_set_stmtEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX23free_arena_for_set_stmtEv
func F__ZN3LEX23free_arena_for_set_stmtEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX25restore_set_statement_varEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25restore_set_statement_varEv
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK3LEX23is_partition_managementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK3LEX23is_partition_managementEv
func F__ZNK3LEX23is_partition_managementEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX11create_unitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX11create_unitEP13st_select_lex
func F__ZN3LEX11create_unitEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN3LEX25sf_return_fill_definitionERK17Lex_field_type_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX25sf_return_fill_definitionERK17Lex_field_type_st
func F__ZN3LEX25sf_return_fill_definitionERK17Lex_field_type_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list
func F__ZN3LEX29sf_return_fill_definition_rowEP19Row_definition_list(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX36sf_return_fill_definition_rowtype_ofERK22Qualified_column_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX36sf_return_fill_definition_rowtype_ofERK22Qualified_column_ident
func F__ZN3LEX36sf_return_fill_definition_rowtype_ofERK22Qualified_column_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident
func F__ZN3LEX33sf_return_fill_definition_type_ofERK22Qualified_column_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string
func F__ZNK3LEX13find_type_defERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX17make_fetch_targetEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN3LEX24sp_add_for_loop_variableEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX24sp_add_for_loop_variableEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_
func F__ZN3LEX24sp_add_for_loop_variableEP3THDPK25st_mysql_const_lex_stringP4ItemRS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor
func F__ZN3LEX37sp_for_loop_implicit_cursor_statementEP3THDP22Lex_for_loop_bounds_stP13sp_lex_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb
func F__ZN3LEX17sp_declare_cursorEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX21sp_for_loop_conditionEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX21sp_for_loop_conditionEP3THDRK15Lex_for_loop_st
func F__ZN3LEX21sp_for_loop_conditionEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX24sp_while_loop_expressionEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD11parse_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD11parse_errorEv
func F__ZN3THD11parse_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st
func F__ZN3LEX32sp_for_loop_outer_block_finalizeEP3THDRK15Lex_for_loop_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex
func F__ZN3LEX23sp_open_cursor_for_stmtEP3THDPK25st_mysql_const_lex_stringP13sp_lex_cursorP22List_sp_assignment_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st
func F__ZN3LEX8sp_closeEP3THDRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi
func F__ZN3LEX31sp_handler_declaration_finalizeEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX26sp_block_init_package_bodyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX26sp_block_init_package_bodyEP3THD
func F__ZN3LEX26sp_block_init_package_bodyEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string
func F__ZN3LEX13sp_block_initEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_
func F__ZN3LEX12make_sp_nameEP3THDRK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX25make_sp_head_no_recursiveEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX25make_sp_head_no_recursiveEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type
func F__ZN3LEX25make_sp_head_no_recursiveEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type
func F__ZN3LEX12make_sp_headEP3THDPK7sp_namePK10Sp_handler22enum_sp_aggregate_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3LEX14get_sp_packageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3LEX14get_sp_packageEv
func F__ZNK3LEX14get_sp_packageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX26sp_body_finalize_procedureEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX26sp_body_finalize_procedureEP3THD
func F__ZN3LEX26sp_body_finalize_procedureEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX25sp_body_finalize_functionEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX25sp_body_finalize_functionEP3THD
func F__ZN3LEX25sp_body_finalize_functionEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX22sp_body_finalize_eventEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX22sp_body_finalize_eventEP3THD
func F__ZN3LEX22sp_body_finalize_eventEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name
func F__ZN3LEX47stmt_create_stored_function_finalize_standaloneEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb
func F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN3LEX22sp_while_loop_finalizeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX22sp_while_loop_finalizeEP3THD
func F__ZN3LEX22sp_while_loop_finalizeEP3THD(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident
func F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX23create_item_func_setvalEP3THDP11Table_ident15Longlong_hybridyb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX23create_item_func_setvalEP3THDP11Table_ident15Longlong_hybridyb
func F__ZN3LEX23create_item_func_setvalEP3THDP11Table_ident15Longlong_hybridyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item
func F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_
func F__ZN3LEX17create_item_limitEP3THDPK16Lex_ident_cli_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item
func F__ZN3LEX17set_user_variableEP3THDPK25st_mysql_const_lex_stringP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX19set_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX12set_variableEPK16Lex_ident_sys_stS2_P4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item
func F__ZN3LEX19set_system_variableEP3THD13enum_var_typePK16Lex_ident_sys_stS5_P4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item
func F__ZN3LEX27set_default_system_variableE13enum_var_typePK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item
func F__ZN13st_select_lex41check_cond_extraction_for_grouping_fieldsEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27set_statement_var_if_existsP3THDPKcmy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27set_statement_var_if_existsP3THDPKcmy
func F__Z27set_statement_var_if_existsP3THDPKcmy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN3LEX17sp_add_agg_cfetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_add_agg_cfetchEv
func F__ZN3LEX17sp_add_agg_cfetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident
func F__ZN3LEX14add_alter_viewEP3THDt14enum_view_suidP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name
func F__ZN3LEX23show_routine_code_startEP3THD16enum_sql_commandP7sp_name(m *base.Module) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX20call_statement_startEP3THDPK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX22make_item_func_sysdateEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX22make_item_func_sysdateEP3THDj
func F__ZN3LEX22make_item_func_sysdateEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_RK21Lex_substring_spec_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE
func F__ZN3LEX21make_item_func_substrEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX22make_item_func_replaceEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX22make_item_func_replaceEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE
func F__ZN3LEX22make_item_func_replaceEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_RK11Lex_trim_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE
func F__ZN3LEX19make_item_func_trimEP3THDRK16Lex_ident_cli_stS4_P4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st
func F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st
func F__ZN16Lex_ident_sys_st12copy_keywordEPK3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX19part_values_currentEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19part_values_currentEP3THD
func F__ZN3LEX19part_values_currentEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX19part_values_historyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX19part_values_historyEP3THD
func F__ZN3LEX19part_values_historyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX40last_field_generated_always_as_row_startEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX40last_field_generated_always_as_row_startEv
func F__ZN3LEX40last_field_generated_always_as_row_startEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX38last_field_generated_always_as_row_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX38last_field_generated_always_as_row_endEv
func F__ZN3LEX38last_field_generated_always_as_row_endEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex
func F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit
func F__ZN3LEX28create_item_query_expressionEP3THDP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb
func F__ZN3LEX36add_primary_to_query_expression_bodyEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb
func F__ZN3LEX47add_primary_to_query_expression_body_ext_parensEP18st_select_lex_unitP13st_select_lex15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit
func F__ZN3LEX42parsed_multi_operand_query_expression_bodyEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX33add_tail_to_query_expression_bodyEP18st_select_lex_unitP20Lex_order_limit_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX33add_tail_to_query_expression_bodyEP18st_select_lex_unitP20Lex_order_limit_lock
func F__ZN3LEX33add_tail_to_query_expression_bodyEP18st_select_lex_unitP20Lex_order_limit_lock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN3LEX15select_finalizeEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX15select_finalizeEP18st_select_lex_unit
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit15Lex_select_lock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb
func F__ZN3LEX31sp_proc_stmt_statement_finalizeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex31pushdown_cond_into_where_clauseEP3THDP4ItemPS3_MS2_FS3_S1_PhES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex31pushdown_cond_into_where_clauseEP3THDP4ItemPS3_MS2_FS3_S1_PhES5_
func F__ZN13st_select_lex31pushdown_cond_into_where_clauseEP3THDP4ItemPS3_MS2_FS3_S1_PhES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z31mark_or_conds_to_avoid_pushdownP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31mark_or_conds_to_avoid_pushdownP4Item
func F__Z31mark_or_conds_to_avoid_pushdownP4Item(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex20save_item_list_namesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex20save_item_list_namesEP3THD
func F__ZN13st_select_lex20save_item_list_namesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX19stmt_install_pluginERK14DDL_options_stRK16Lex_ident_sys_stRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX19stmt_install_pluginERK14DDL_options_stRK16Lex_ident_sys_stRK25st_mysql_const_lex_string
func F__ZN3LEX19stmt_install_pluginERK14DDL_options_stRK16Lex_ident_sys_stRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st
func F__ZN3LEX29stmt_uninstall_plugin_by_nameERK14DDL_options_stRK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string
func F__ZN3LEX31stmt_uninstall_plugin_by_sonameERK14DDL_options_stRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item
func F__ZN3LEX12stmt_prepareERK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E
func F__ZN3LEX22stmt_execute_immediateEP4ItemP4ListIS0_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX12stmt_executeERK16Lex_ident_sys_stP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX12stmt_executeERK16Lex_ident_sys_stP4ListI4ItemE
func F__ZN3LEX12stmt_executeERK16Lex_ident_sys_stP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX16stmt_alter_tableEP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX16stmt_alter_tableEP11Table_ident
func F__ZN3LEX16stmt_alter_tableEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string
func F__ZN3LEX24stmt_create_udf_functionERK14DDL_options_st22enum_sp_aggregate_typeRK16Lex_ident_sys_st11Item_resultRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX33stmt_create_stored_function_startERK14DDL_options_st22enum_sp_aggregate_typePK7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX33stmt_create_stored_function_startERK14DDL_options_st22enum_sp_aggregate_typePK7sp_name
func F__ZN3LEX33stmt_create_stored_function_startERK14DDL_options_st22enum_sp_aggregate_typePK7sp_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX17stmt_drop_routineEPK10Sp_handlerRK14DDL_options_stRK16Lex_ident_sys_stS8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX17stmt_drop_routineEPK10Sp_handlerRK14DDL_options_stRK16Lex_ident_sys_stS8_
func F__ZN3LEX17stmt_drop_routineEPK10Sp_handlerRK14DDL_options_stRK16Lex_ident_sys_stS8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN17Lex_field_type_st24set_handler_length_flagsEPK12Type_handlerRK21Lex_length_and_dec_stj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_field_type_st24set_handler_length_flagsEPK12Type_handlerRK21Lex_length_and_dec_stj
func F__ZN17Lex_field_type_st24set_handler_length_flagsEPK12Type_handlerRK21Lex_length_and_dec_stj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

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

//go:linkname F__ZN3LEX22sp_if_after_statementsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX22sp_if_after_statementsEP3THD
func F__ZN3LEX22sp_if_after_statementsEP3THD(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_
func F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_process_optimizer_costs github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_process_optimizer_costs
func F_process_optimizer_costs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9READ_INFO11read_mbtailEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9READ_INFO11read_mbtailEP6String
func F__ZN9READ_INFO11read_mbtailEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17my_locale_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17my_locale_by_nameRK25st_mysql_const_lex_string
func F__Z17my_locale_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj
func F__ZL27ora_join_process_expressionP3THDP4ItemP9table_posj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23process_inner_relationsP3THDP9table_posPjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL23process_inner_relationsP3THDP9table_posPjj
func F__ZL23process_inner_relationsP3THDP9table_posPjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Item_func_equalC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Item_func_equalC2EP3THDP4ItemS3_
func F__ZN15Item_func_equalC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b
func F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__Z15is_update_query16enum_sql_command github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15is_update_query16enum_sql_command
func F__Z15is_update_query16enum_sql_command(m *base.Module, l0 int32) int32

//go:linkname F__Z11alloc_queryP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11alloc_queryP3THDPKcm
func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11mysql_parseP3THDPcjP12Parser_state github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11mysql_parseP3THDPcjP12Parser_state
func F__Z11mysql_parseP3THDPcjP12Parser_state(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18log_slow_statementP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18log_slow_statementP3THD
func F__Z18log_slow_statementP3THD(m *base.Module, l0 int32)

//go:linkname F__Z21mysql_execute_commandP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21mysql_execute_commandP3THDb
func F__Z21mysql_execute_commandP3THDb(m *base.Module, l0 int32) int32

//go:linkname F__Z10free_itemsP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10free_itemsP4Item
func F__Z10free_itemsP4Item(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z18check_ident_lengthPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18check_ident_lengthPK25st_mysql_const_lex_string
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13my_yyoverflowPPsPP7YYSTYPEPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13my_yyoverflowPPsPP7YYSTYPEPm
func F__Z13my_yyoverflowPPsPP7YYSTYPEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16mysql_new_selectP3LEXbP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16mysql_new_selectP3LEXbP13st_select_lex
func F__Z16mysql_new_selectP3LEXbP13st_select_lex(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD
func F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string
func F__Z26create_select_for_variableP3THDP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16add_proc_to_listP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16add_proc_to_listP3THDP4Item
func F__Z16add_proc_to_listP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex16init_nested_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16init_nested_joinEP3THD
func F__ZN13st_select_lex16init_nested_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex15end_nested_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex15end_nested_joinEP3THD
func F__ZN13st_select_lex15end_nested_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex14nest_last_joinEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14nest_last_joinEP3THD
func F__ZN13st_select_lex14nest_last_joinEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST
func F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b
func F__ZN13st_select_lex22add_cross_joined_tableEP10TABLE_LISTS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex18convert_right_joinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex18convert_right_joinEv
func F__ZN13st_select_lex18convert_right_joinEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame
func F__ZN13st_select_lex14add_window_defEP3THDP25st_mysql_const_lex_stringS3_10SQL_I_ListI8st_orderES6_P12Window_frame(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame
func F__ZN13st_select_lex15add_window_specEP3THDP25st_mysql_const_lex_string10SQL_I_ListI8st_orderES6_P12Window_frame(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14normalize_condP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14normalize_condP3THDP4Item
func F__Z14normalize_condP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11add_join_onP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11add_join_onP3THDP10TABLE_LISTP4Item
func F__Z11add_join_onP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX
func F__Z42multi_delete_set_locks_and_link_aux_tablesP3LEX(m *base.Module, l0 int32) int32

//go:linkname F__Z17negate_expressionP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17negate_expressionP3THDP4Item
func F__Z17negate_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb
func F__Z24check_string_char_lengthPK25st_mysql_const_lex_stringjmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15check_host_nameP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15check_host_nameP25st_mysql_const_lex_string
func F__Z15check_host_nameP25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z22check_part_func_fieldsPP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22check_part_func_fieldsPP5Fieldb
func F__Z22check_part_func_fieldsPP5Fieldb(m *base.Module, l0 int32) int32

//go:linkname F__ZL21handle_list_of_fieldsP3THD13List_iteratorIKcEP5TABLEP14partition_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21handle_list_of_fieldsP3THD13List_iteratorIKcEP5TABLEP14partition_infob
func F__ZL21handle_list_of_fieldsP3THD13List_iteratorIKcEP5TABLEP14partition_infob(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20fix_fields_part_funcP3THDP4ItemP5TABLEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL20fix_fields_part_funcP3THDP4ItemP5TABLEbb
func F__ZL20fix_fields_part_funcP3THDP4ItemP5TABLEbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22mysql_unpack_partitionP3THDPcjP5TABLEbP10handlertonPb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22mysql_unpack_partitionP3THDPcjP5TABLEbP10handlertonPb
func F__Z22mysql_unpack_partitionP3THDPcjP5TABLEbP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z32get_partition_field_store_lengthP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z32get_partition_field_store_lengthP5Field
func F__Z32get_partition_field_store_lengthP5Field(m *base.Module, l0 int32) int32

//go:linkname F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi
func F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12reap_pluginsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL12reap_pluginsv
func F__ZL12reap_pluginsv(m *base.Module)

//go:linkname F__ZL19plugin_deinitializeP13st_plugin_intb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19plugin_deinitializeP13st_plugin_intb
func F__ZL19plugin_deinitializeP13st_plugin_intb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL10plugin_delP13st_plugin_intj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10plugin_delP13st_plugin_intj
func F__ZL10plugin_delP13st_plugin_intj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL20plugin_do_initializeP13st_plugin_intRj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20plugin_do_initializeP13st_plugin_intRj
func F__ZL20plugin_do_initializeP13st_plugin_intRj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m
func F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL13find_bookmarkPKcS0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL13find_bookmarkPKcS0_i
func F__ZL13find_bookmarkPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_
func F__Z17plugin_dl_foreachP3THDPK25st_mysql_const_lex_stringPFcS0_P13st_plugin_intPvES6_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12find_sys_varP3THDPKcmbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12find_sys_varP3THDPKcmbb
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30sync_dynamic_session_variablesP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z30sync_dynamic_session_variablesP3THDb
func F__Z30sync_dynamic_session_variablesP3THDb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL12register_varPKcS0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12register_varPKcS0_i
func F__ZL12register_varPKcS0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj
func F__ZN9sp_cursor24open_from_dynamic_stringEP3THDjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22reinit_stmt_before_useP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22reinit_stmt_before_useP3THDP3LEX
func F__Z22reinit_stmt_before_useP3THDP3LEX(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20TRIGGER_RENAME_PARAMD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20TRIGGER_RENAME_PARAMD2Ev
func F__ZN20TRIGGER_RENAME_PARAMD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z10sub_selectP4JOINP13st_join_tableb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10sub_selectP4JOINP13st_join_tableb
func F__Z10sub_selectP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex
func F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__ZN4JOIN6reinitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN6reinitEv
func F__ZN4JOIN6reinitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit
func F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST
func F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN14prepare_stage2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4JOIN14prepare_stage2Ev
func F__ZN4JOIN14prepare_stage2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb
func F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL29build_bitmap_for_nested_joinsP4ListI10TABLE_LISTEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL29build_bitmap_for_nested_joinsP4ListI10TABLE_LISTEj
func F__ZL29build_bitmap_for_nested_joinsP4ListI10TABLE_LISTEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9and_condsP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9and_condsP3THDP4ItemS2_
func F__Z9and_condsP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL13optimize_condP4JOINP4ItemP4ListI10TABLE_LISTEbPNS1_11cond_resultEPP10COND_EQUALi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13optimize_condP4JOINP4ItemP4ListI10TABLE_LISTEbPNS1_11cond_resultEPP10COND_EQUALi
func F__ZL13optimize_condP4JOINP4ItemP4ListI10TABLE_LISTEbPNS1_11cond_resultEPP10COND_EQUALi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL15optimize_rownumP3THDP18st_select_lex_unitP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL15optimize_rownumP3THDP18st_select_lex_unitP4Item
func F__ZL15optimize_rownumP3THDP18st_select_lex_unitP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb
func F__Z29make_cond_for_table_from_predP3THDP4ItemS2_yyibbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL12remove_constP4JOINP8st_orderP4ItembPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12remove_constP4JOINP8st_orderP4ItembPb
func F__ZL12remove_constP4JOINP8st_orderP4ItembPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20make_join_statisticsP4JOINR4ListI10TABLE_LISTEP16st_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20make_join_statisticsP4JOINR4ListI10TABLE_LISTEP16st_dynamic_array
func F__ZL20make_join_statisticsP4JOINR4ListI10TABLE_LISTEP16st_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN15optimize_stage2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN15optimize_stage2Ev
func F__ZN4JOIN15optimize_stage2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item
func F__ZL32process_direct_rownum_comparisonP3THDP18st_select_lex_unitP4Item(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4JOIN45transform_all_conds_and_on_exprs_in_join_listEP3THDP4ListI10TABLE_LISTEM4ItemFPS6_S1_PhE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN45transform_all_conds_and_on_exprs_in_join_listEP3THDP4ListI10TABLE_LISTEM4ItemFPS6_S1_PhE
func F__ZN4JOIN45transform_all_conds_and_on_exprs_in_join_listEP3THDP4ListI10TABLE_LISTEM4ItemFPS6_S1_PhE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb
func F__Z22sort_and_filter_keyuseP4JOINP16st_dynamic_arraybb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string
func F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb
func F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN4execEv
func F__ZN4JOIN4execEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj
func F__ZL13add_key_fieldP4JOINPP9KEY_FIELDjP14Item_bool_funcP5FieldbPP4ItemjyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__ZN28Range_rowid_filter_cost_info12apply_filterEP3THDP5TABLEP13ALL_READ_COSTPdS6_jd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN28Range_rowid_filter_cost_info12apply_filterEP3THDP5TABLEP13ALL_READ_COSTPdS6_jd
func F__ZN28Range_rowid_filter_cost_info12apply_filterEP3THDP5TABLEP13ALL_READ_COSTPdS6_jd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64) int32

//go:linkname F__Z16hash_join_fanoutP4JOINP13st_join_tableydP8keyuse_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16hash_join_fanoutP4JOINP13st_join_tableydP8keyuse_tPb
func F__Z16hash_join_fanoutP4JOINP13st_join_tableydP8keyuse_tPb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 float64, l4 int32, l5 int32) float64

//go:linkname F__ZL19cost_for_index_readPK3THDPK5TABLEjyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19cost_for_index_readPK3THDPK5TABLEjyb
func F__ZL19cost_for_index_readPK3THDPK5TABLEjyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)

//go:linkname F__ZN13st_join_table22calc_used_field_lengthEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table22calc_used_field_lengthEb
func F__ZN13st_join_table22calc_used_field_lengthEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_join_table41keyuse_is_valid_for_access_in_chosen_planEP4JOINP8keyuse_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table41keyuse_is_valid_for_access_in_chosen_planEP4JOINP8keyuse_t
func F__ZN13st_join_table41keyuse_is_valid_for_access_in_chosen_planEP4JOINP8keyuse_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN7handler16ha_write_tmp_rowEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler16ha_write_tmp_rowEPh
func F__ZN7handler16ha_write_tmp_rowEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15find_item_equalP10COND_EQUALP5FieldPb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15find_item_equalP10COND_EQUALP5FieldPb
func F__Z15find_item_equalP10COND_EQUALP5FieldPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_equal3addEP4ItemP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_equal3addEP4ItemP11st_mem_root
func F__ZN10Item_equal3addEP4ItemP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12Item_func_eqC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_eqC2EP3THDP4ItemS3_
func F__ZN12Item_func_eqC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25cond_has_datetime_is_nullP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25cond_has_datetime_is_nullP4Item
func F__Z25cond_has_datetime_is_nullP4Item(m *base.Module, l0 int32) int32

//go:linkname F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Virtual_tmp_tablenwEmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Virtual_tmp_tablenwEmP3THD
func F__ZN17Virtual_tmp_tablenwEmP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Virtual_tmp_table4initEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Virtual_tmp_table4initEj
func F__ZN17Virtual_tmp_table4initEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Virtual_tmp_table4openEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Virtual_tmp_table4openEv
func F__ZN17Virtual_tmp_table4openEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN5clearEPy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN5clearEPy
func F__ZN4JOIN5clearEPy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref
func F__Z14join_read_key2P3THDP13st_join_tableP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11test_if_refP4ItemP10Item_fieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11test_if_refP4ItemP10Item_fieldS0_
func F__Z11test_if_refP4ItemP10Item_fieldS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Sql_cmd_dml13execute_innerEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Sql_cmd_dml13execute_innerEP3THD
func F__ZN11Sql_cmd_dml13execute_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14servers_reloadP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14servers_reloadP3THD
func F__Z14servers_reloadP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN14select_handler7executeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14select_handler7executeEv
func F__ZN14select_handler7executeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values
func F__Z23get_lookup_field_valuesP3THDP4ItembP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name
func F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15add_status_varsP17st_mysql_show_var github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15add_status_varsP17st_mysql_show_var
func F__Z15add_status_varsP17st_mysql_show_var(m *base.Module, l0 int32) int32

//go:linkname F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb
func F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19create_schema_tableP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19create_schema_tableP3THDP10TABLE_LIST
func F__Z19create_schema_tableP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table
func F__Z18make_schema_selectP3THDP13st_select_lexP15st_schema_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_errno_to_sqlstate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_errno_to_sqlstate
func F_mysql_errno_to_sqlstate(m *base.Module, l0 int32) int32

//go:linkname F__ZN19TABLE_STATISTICS_CBD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19TABLE_STATISTICS_CBD2Ev
func F__ZN19TABLE_STATISTICS_CBD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb
func F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN13Binary_string12copy_or_moveEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string12copy_or_moveEPKcm
func F__ZN13Binary_string12copy_or_moveEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode
func F__Z16explain_filenameP3THDPKcPcj26enum_explain_filename_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21filename_to_tablenamePKcPcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21filename_to_tablenamePKcPcmb
func F__Z21filename_to_tablenamePKcPcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21tablename_to_filenamePKcPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21tablename_to_filenamePKcPcm
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj
func F__ZN17Column_definition22prepare_stage2_typelibEPKcjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK17Column_definition17pack_flag_numericEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK17Column_definition17pack_flag_numericEv
func F__ZNK17Column_definition17pack_flag_numericEv(m *base.Module, l0 int32) int32

//go:linkname F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc
func F__Z23validate_comment_lengthP3THDP25st_mysql_const_lex_stringmjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_
func F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry
func F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32)

//go:linkname F__ZL14create_ddl_logv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14create_ddl_logv
func F__ZL14create_ddl_logv(m *base.Module) int32

//go:linkname F__ZL29ddl_log_execute_entry_no_lockP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL29ddl_log_execute_entry_no_lockP3THDj
func F__ZL29ddl_log_execute_entry_no_lockP3THDj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24ddl_log_execute_recoveryv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24ddl_log_execute_recoveryv
func F__Z24ddl_log_execute_recoveryv(m *base.Module) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAM5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20TRIGGER_RENAME_PARAM5resetEv
func F__ZN20TRIGGER_RENAME_PARAM5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_listD2Ev
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_
func F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list29change_table_name_in_triggersEP3THDPK25st_mysql_const_lex_stringS4_S4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list29change_table_name_in_triggersEP3THDPK25st_mysql_const_lex_stringS4_S4_S4_
func F__ZN19Table_triggers_list29change_table_name_in_triggersEP3THDPK25st_mysql_const_lex_stringS4_S4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_
func F__ZN19Table_triggers_list18prepare_for_renameEP3THDP20TRIGGER_RENAME_PARAMRK12Lex_ident_dbRK15Lex_ident_tableS9_S6_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18st_select_lex_unit10exec_innerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18st_select_lex_unit10exec_innerEv
func F__ZN18st_select_lex_unit10exec_innerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit23set_direct_union_resultEP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit23set_direct_union_resultEP13select_result
func F__ZN18st_select_lex_unit23set_direct_union_resultEP13select_result(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit12prepare_joinEP3THDP13st_select_lexP13select_resultyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18st_select_lex_unit12prepare_joinEP3THDP13st_select_lexP13select_resultyb
func F__ZN18st_select_lex_unit12prepare_joinEP3THDP13st_select_lexP13select_resultyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZN13st_select_lex7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex7cleanupEv
func F__ZN13st_select_lex7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit21join_union_item_typesEP3THDR4ListI4ItemEj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit21join_union_item_typesEP3THDR4ListI4ItemEj
func F__ZN18st_select_lex_unit21join_union_item_typesEP3THDR4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18st_select_lex_unit4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit4execEv
func F__ZN18st_select_lex_unit4execEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit9send_dataER4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11select_unit9send_dataER4ListI4ItemE
func F__ZN11select_unit9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25find_unit_handler_for_lexP3THDP13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL25find_unit_handler_for_lexP3THDP13st_select_lexP18st_select_lex_unit
func F__ZL25find_unit_handler_for_lexP3THDP13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit14exec_recursiveEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18st_select_lex_unit14exec_recursiveEv
func F__ZN18st_select_lex_unit14exec_recursiveEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit18set_unique_excludeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18st_select_lex_unit18set_unique_excludeEv
func F__ZN18st_select_lex_unit18set_unique_excludeEv(m *base.Module, l0 int32)

//go:linkname F__ZN14Sql_cmd_update19update_single_tableEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Sql_cmd_update19update_single_tableEP3THD
func F__ZN14Sql_cmd_update19update_single_tableEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21check_duplicate_namesP3THDR4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21check_duplicate_namesP3THDR4ListI4ItemEb
func F__Z21check_duplicate_namesP3THDR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Gcalc_function14count_internalEPKcjPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Gcalc_function14count_internalEPKcjPS1_
func F__ZN14Gcalc_function14count_internalEPKcjPS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN27Gcalc_operation_transporter9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN27Gcalc_operation_transporter9add_pointEdd
func F__ZN27Gcalc_operation_transporter9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN21Gcalc_result_receiver9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Gcalc_result_receiver9add_pointEdd
func F__ZN21Gcalc_result_receiver9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__Z15gcalc_sub_coordPjiPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15gcalc_sub_coordPjiPKjS1_
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16gcalc_mul_coord1PjPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16gcalc_mul_coord1PjPKjS1_
func F__Z16gcalc_mul_coord1PjPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv
func F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv
func F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator4stepEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Gcalc_scan_iterator4stepEv
func F__ZN19Gcalc_scan_iterator4stepEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj
func F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Object_creation_ctx11restore_envEP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Object_creation_ctx11restore_envEP3THDPS_
func F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori
func F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh
func F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL25unpack_vcol_info_from_frmP3THDP5TABLEP6StringPP19Virtual_column_infoPb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL25unpack_vcol_info_from_frmP3THDP5TABLEP6StringPP19Virtual_column_infoPb
func F__ZL25unpack_vcol_info_from_frmP3THDP5TABLEP6StringPP19Virtual_column_infoPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE
func F__ZN19Virtual_column_info18fix_and_check_exprEP3THDP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z16append_unescapedP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16append_unescapedP6StringPKcmb
func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb
func F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z17check_column_nameRK11Lex_cstring github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17check_column_nameRK11Lex_cstring
func F__Z17check_column_nameRK11Lex_cstring(m *base.Module, l0 int32) int32

//go:linkname F__ZNK5TABLE14fill_item_listEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5TABLE14fill_item_listEP4ListI4ItemE
func F__ZNK5TABLE14fill_item_listEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10TABLE_LIST24create_field_translationEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST24create_field_translationEP3THD
func F__ZN10TABLE_LIST24create_field_translationEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb
func F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10TABLE_LIST17prep_check_optionEP3THDh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17prep_check_optionEP3THDh
func F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST13cleanup_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10TABLE_LIST13cleanup_itemsEv
func F__ZN10TABLE_LIST13cleanup_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZN20Field_iterator_table11create_itemEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20Field_iterator_table11create_itemEP3THD
func F__ZN20Field_iterator_table11create_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE30mark_columns_needed_for_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5TABLE30mark_columns_needed_for_insertEv
func F__ZN5TABLE30mark_columns_needed_for_insertEv(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST19process_index_hintsEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST19process_index_hintsEP5TABLE
func F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17init_mdl_requestsP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17init_mdl_requestsP10TABLE_LIST
func F__Z17init_mdl_requestsP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE15vers_update_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE15vers_update_endEv
func F__ZN5TABLE15vers_update_endEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv
func F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b
func F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb
func F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb
func F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10TABLE_LIST14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST14handle_derivedEP3LEXj
func F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE
func F__ZN10TABLE_LIST22is_the_same_definitionEP3THDP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST19save_original_namesEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10TABLE_LIST19save_original_namesEP13st_select_lex
func F__ZN10TABLE_LIST19save_original_namesEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8TR_tableC2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableC2EP3THDb
func F__ZN8TR_tableC2EP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8TR_tableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8TR_tableD2Ev
func F__ZN8TR_tableD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN8TR_table5queryEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8TR_table5queryEy
func F__ZN8TR_table5queryEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN18Vers_history_point8fix_itemEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Vers_history_point8fix_itemEv
func F__ZN18Vers_history_point8fix_itemEv(m *base.Module, l0 int32)

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t
func F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb
func F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18tz_init_table_listP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18tz_init_table_listP10TABLE_LIST
func F__ZL18tz_init_table_listP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__Z10my_tz_findP3THDPK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z10my_tz_findP3THDPK6String
func F__Z10my_tz_findP3THDPK6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10my_tz_freev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10my_tz_freev
func F__Z10my_tz_freev(m *base.Module)

//go:linkname F_XXH3_64bits_digest github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_XXH3_64bits_digest
func F_XXH3_64bits_digest(m *base.Module, l0 int32) int64

//go:linkname F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE
func F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj
func F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO
func F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj
func F__ZN14partition_info32set_up_defaults_for_partitioningEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info14vers_init_infoEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14partition_info14vers_init_infoEP3THD
func F__ZN14partition_info14vers_init_infoEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16check_engine_mixEP10handlertonb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14partition_info16check_engine_mixEP10handlertonb
func F__ZN14partition_info16check_engine_mixEP10handlertonb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info15fix_parser_dataEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info15fix_parser_dataEP3THD
func F__ZN14partition_info15fix_parser_dataEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info13set_part_exprEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14partition_info13set_part_exprEP3THDP4Itemb
func F__ZN14partition_info13set_part_exprEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info22report_part_expr_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14partition_info22report_part_expr_errorEb
func F__ZN14partition_info22report_part_expr_errorEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14partition_info13add_max_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info13add_max_valueEP3THD
func F__ZN14partition_info13add_max_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16add_column_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info16add_column_valueEP3THD
func F__ZN14partition_info16add_column_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16init_column_partEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info16init_column_partEP3THD
func F__ZN14partition_info16init_column_partEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD
func F__ZN14partition_info36reorganize_into_single_field_col_valEP3THD(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z24init_global_client_statsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24init_global_client_statsv
func F__Z24init_global_client_statsv(m *base.Module)

//go:linkname F__Z23init_global_index_statsv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23init_global_index_statsv
func F__Z23init_global_index_statsv(m *base.Module)

//go:linkname F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string
func F__ZN10Alter_info23set_requested_algorithmEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string
func F__ZN10Alter_info18set_requested_lockEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb
func F__ZN22Sql_cmd_truncate_table16handler_truncateEP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Set_signal_information5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Set_signal_information5clearEv
func F__ZN22Set_signal_information5clearEv(m *base.Module, l0 int32)

//go:linkname F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string
func F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z15mhnsw_read_nextP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15mhnsw_read_nextP5TABLE
func F__Z15mhnsw_read_nextP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4syncEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4syncEv
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEE4syncEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18ut_print_timestampP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ut_print_timestampP8_IO_FILE
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32)

//go:linkname F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc
func F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9ut_strerr7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9ut_strerr7dberr_t
func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32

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

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_
func F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tpool_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_tpool_wait_begin
func F_tpool_wait_begin(m *base.Module)

//go:linkname F_tpool_wait_end github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_tpool_wait_end
func F_tpool_wait_end(m *base.Module)

//go:linkname F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE
func F__ZN5tpool19thread_pool_generic8get_taskEPNS_11worker_dataEPPNS_4taskE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv
func F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm
func F__ZN5tpool14circular_queueIPNS_4taskEE6resizeEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5tpool26create_thread_pool_genericEii github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool26create_thread_pool_genericEii
func F__ZN5tpool26create_thread_pool_genericEii(m *base.Module) int32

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

//go:linkname F__ZN8Datafile19validate_first_pageEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Datafile19validate_first_pageEPKh
func F__ZN8Datafile19validate_first_pageEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE
func F__ZN14RemoteDatafile16delete_link_fileEN3st_4spanIKcEE(m *base.Module, l0 int32)

//go:linkname F__ZN13SysTablespace14open_or_createEbbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13SysTablespace14open_or_createEbbPm
func F__ZN13SysTablespace14open_or_createEbbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z9flst_initRK11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z9flst_initRK11buf_block_tPhP5mtr_t
func F__Z9flst_initRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t
func F__ZL14flst_zero_bothRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL20lock_prdt_consistentP9lock_prdtS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20lock_prdt_consistentP9lock_prdtS0_m
func F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t
func F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t
func F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25lock_place_prdt_page_lock9page_id_tP12dict_index_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25lock_place_prdt_page_lock9page_id_tP12dict_index_tP9que_thr_t
func F__Z25lock_place_prdt_page_lock9page_id_tP12dict_index_tP9que_thr_t(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t
func F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb
func F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm
func F__ZL37opt_look_for_col_in_comparison_beforemmP11func_node_tP10sel_node_tmPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19buf_buddy_alloc_lowmPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19buf_buddy_alloc_lowmPb
func F__Z19buf_buddy_alloc_lowmPb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18buf_buddy_free_lowPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18buf_buddy_free_lowPvm
func F__Z18buf_buddy_free_lowPvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm
func F__ZL26buf_buddy_remove_from_freeP16buf_buddy_free_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_page_t9read_waitEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_page_t9read_waitEP5trx_t
func F__ZN10buf_page_t9read_waitEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12dtuple_printP8_IO_FILEPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12dtuple_printP8_IO_FILEPK8dtuple_t
func F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_undo_try_truncateP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21trx_undo_try_truncateP5trx_t
func F__Z21trx_undo_try_truncateP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t
func F__ZL22trx_undo_header_createP11buf_block_tyP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14init_crypt_keyP12crypt_info_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL14init_crypt_keyP12crypt_info_tb
func F__ZL14init_crypt_keyP12crypt_info_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z14log_crypt_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14log_crypt_initv
func F__Z14log_crypt_initv(m *base.Module) int32

//go:linkname F__Z29log_crypt_read_checkpoint_bufPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29log_crypt_read_checkpoint_bufPKh
func F__Z29log_crypt_read_checkpoint_bufPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_posix_fadvise github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_posix_fadvise
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t
func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11dict_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11dict_createv
func F__Z11dict_createv(m *base.Module) int32

//go:linkname F__Z9dict_bootv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z9dict_bootv
func F__Z9dict_bootv(m *base.Module) int32

//go:linkname F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc
func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_fgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fgetc
func F_fgetc(m *base.Module, l0 int32) int32

//go:linkname F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t
func F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z27row_mysql_read_true_varcharPmPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27row_mysql_read_true_varcharPmPKhm
func F__Z27row_mysql_read_true_varcharPmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm
func F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20row_insert_for_mysqlPKhP14row_prebuilt_t10ins_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20row_insert_for_mysqlPKhP14row_prebuilt_t10ins_mode_t
func F__Z20row_insert_for_mysqlPKhP14row_prebuilt_t10ins_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t
func F__Z30row_get_prebuilt_update_vectorP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20row_update_for_mysqlP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20row_update_for_mysqlP14row_prebuilt_t
func F__Z20row_update_for_mysqlP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20row_unlock_for_mysqlP14row_prebuilt_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20row_unlock_for_mysqlP14row_prebuilt_tm
func F__Z20row_unlock_for_mysqlP14row_prebuilt_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi
func F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t
func F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t
func F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t
func F__Z24rtr_merge_and_update_mbrP9btr_cur_tS0_PtS1_PhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t
func F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20rtr_check_same_blockP12dict_index_tP9btr_cur_tP11buf_block_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20rtr_check_same_blockP12dict_index_tP9btr_cur_tP11buf_block_tP16mem_block_info_t
func F__Z20rtr_check_same_blockP12dict_index_tP9btr_cur_tP11buf_block_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20mem_heap_create_funcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20mem_heap_create_funcmm
func F__ZL20mem_heap_create_funcmm(m *base.Module, l0 int32) int32

//go:linkname F__Z23tab_create_graph_createP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23tab_create_graph_createP12dict_table_tP16mem_block_info_t
func F__Z23tab_create_graph_createP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10dict_sys_t15load_sys_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10dict_sys_t15load_sys_tablesEv
func F__ZN10dict_sys_t15load_sys_tablesEv(m *base.Module) int32

//go:linkname F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t
func F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN5trx_t15rollback_finishEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t15rollback_finishEv
func F__ZN5trx_t15rollback_finishEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_
func F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t
func F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16fts_select_indexPK15charset_info_stPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL16fts_select_indexPK15charset_info_stPKhm
func F__ZL16fts_select_indexPK15charset_info_stPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22fts_optimize_add_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22fts_optimize_add_tableP12dict_table_t
func F__Z22fts_optimize_add_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL20fts_index_cache_initP10ib_alloc_tP17fts_index_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20fts_index_cache_initP10ib_alloc_tP17fts_index_cache_t
func F__ZL20fts_index_cache_initP10ib_alloc_tP17fts_index_cache_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16fts_cache_createP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16fts_cache_createP12dict_table_t
func F__Z16fts_cache_createP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__Z21fts_index_get_charsetP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21fts_index_get_charsetP12dict_index_t
func F__Z21fts_index_get_charsetP12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__Z13fts_clear_allP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_clear_allP12dict_table_t
func F__Z13fts_clear_allP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t
func F__Z28fts_cache_node_add_positionsP11fts_cache_tP10fts_node_tyP11ib_vector_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb
func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fts_lock_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15fts_lock_tablesP5trx_tRK12dict_table_t
func F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15fts_init_doc_idPK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15fts_init_doc_idPK12dict_table_t
func F__Z15fts_init_doc_idPK12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser
func F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser
func F__ZL26fts_tokenize_document_nextP9fts_doc_tmS0_P17st_mysql_ftparser(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t
func F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z14fts_sync_tableP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14fts_sync_tableP12dict_table_tb
func F__Z14fts_sync_tableP12dict_table_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t
func F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy
func F__Z17fts_update_doc_idP12dict_table_tP11upd_field_tPy(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ZN5fts_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5fts_tD2Ev
func F__ZN5fts_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7BtrBulk6insertEP8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6insertEP8dtuple_tm
func F__ZN7BtrBulk6insertEP8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZN7BtrBulk6finishE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6finishE7dberr_t
func F__ZN7BtrBulk6finishE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24row_merge_write_fts_wordP16fts_psort_insertP20fts_tokenizer_word_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL24row_merge_write_fts_wordP16fts_psort_insertP20fts_tokenizer_word_t
func F__ZL24row_merge_write_fts_wordP16fts_psort_insertP20fts_tokenizer_word_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m
func F__Z14row_merge_readRK13pfs_os_file_tmPhS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m
func F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN5trx_t21bulk_insert_apply_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5trx_t21bulk_insert_apply_lowEv
func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32

//go:linkname F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t
func F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy
func F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb
func F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t6x_lockEP8sux_lockI14ssux_lock_implILb1EEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6x_lockEP8sux_lockI14ssux_lock_implILb1EEE
func F__ZN5mtr_t6x_lockEP8sux_lockI14ssux_lock_implILb1EEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t
func F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t
func F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb0EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t
func F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm
func F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t
func F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t
func F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t
func F__Z22row_rec_to_index_entryPKhPK12dict_index_tPKtP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt
func F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t
func F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t
func F__Z38row_upd_changes_field_size_or_externalP12dict_index_tPKtPK5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t
func F__Z39row_upd_build_sec_rec_difference_binaryPKhP12dict_index_tPKtPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm
func F__ZL33row_upd_index_replace_new_col_valP8dfield_tPK12dict_field_tPK10dict_col_tPK11upd_field_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh
func F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm
func F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16pars_like_rebindP10sym_node_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16pars_like_rebindP10sym_node_tPKhm
func F__Z16pars_like_rebindP10sym_node_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_
func F__Z25pars_info_add_str_literalP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm
func F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25pars_info_add_ull_literalP11pars_info_tPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25pars_info_add_ull_literalP11pars_info_tPKcy
func F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t
func F__ZL37dict_stats_update_transient_for_indexP5trx_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t
func F__ZL19btr_pcur_open_levelP10btr_pcur_tmP5mtr_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8ReadView4openEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8ReadView4openEP5trx_t
func F__ZN8ReadView4openEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14mem_heap_allocP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14mem_heap_allocP16mem_block_info_tm
func F__ZL14mem_heap_allocP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__ZNSt3__26__treeImNS_4lessImEE12ut_allocatorImLb1EEE7destroyEPNS_11__tree_nodeImPvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeImNS_4lessImEE12ut_allocatorImLb1EEE7destroyEPNS_11__tree_nodeImPvEE
func F__ZNSt3__26__treeImNS_4lessImEE12ut_allocatorImLb1EEE7destroyEPNS_11__tree_nodeImPvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt
func F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18cmp_rec_rec_simplePKhS0_PKtS2_PK12dict_index_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18cmp_rec_rec_simplePKhS0_PKtS2_PK12dict_index_tP5TABLE
func F__Z18cmp_rec_rec_simplePKhS0_PKtS2_PK12dict_index_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm
func F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t
func F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorI12node_visit_t12ut_allocatorIS1_Lb1EEE9push_backB8ne200100ERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26vectorI12node_visit_t12ut_allocatorIS1_Lb1EEE9push_backB8ne200100ERKS1_
func F__ZNSt3__26vectorI12node_visit_t12ut_allocatorIS1_Lb1EEE9push_backB8ne200100ERKS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14TMLockTrxGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14TMLockTrxGuardD2Ev
func F__ZN14TMLockTrxGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t
func F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb
func F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t
func F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm
func F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t
func F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm
func F__Z15row_search_mvccPh15page_cur_mode_tP14row_prebuilt_tmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_
func F__ZL21row_check_index_matchP14row_prebuilt_tPKhPK12dict_index_tPKtS2_S5_S7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11purge_sys_t10view_guardC2ENS0_5guardE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11purge_sys_t10view_guardC2ENS0_5guardE
func F__ZN11purge_sys_t10view_guardC2ENS0_5guardE(m *base.Module, l0 int32) int32

//go:linkname F__ZN11purge_sys_t10view_guardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11purge_sys_t10view_guardD2Ev
func F__ZN11purge_sys_t10view_guardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_
func F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15que_fork_createP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15que_fork_createP16mem_block_info_t
func F__Z15que_fork_createP16mem_block_info_t(m *base.Module, l0 int32) int32

//go:linkname F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t
func F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t
func F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10trx_rseg_t4initEP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10trx_rseg_t4initEP11fil_space_tj
func F__ZN10trx_rseg_t4initEP11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z33trx_sys_print_mysql_binlog_offsetv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z33trx_sys_print_mysql_binlog_offsetv
func F__Z33trx_sys_print_mysql_binlog_offsetv(m *base.Module)

//go:linkname F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty
func F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z20trx_sys_create_rsegsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20trx_sys_create_rsegsv
func F__Z20trx_sys_create_rsegsv(m *base.Module) int32

//go:linkname F__ZN10lock_sys_t10hash_table6resizeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10lock_sys_t10hash_table6resizeEm
func F__ZN10lock_sys_t10hash_table6resizeEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z27lock_report_trx_id_insanityyPKhP12dict_index_tPKty github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27lock_report_trx_id_insanityyPKhP12dict_index_tPKty
func F__Z27lock_report_trx_id_insanityyPKhP12dict_index_tPKty(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)

//go:linkname F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_
func F__ZN2ib6loggerlsI17rec_offsets_printEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb
func F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t
func F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE
func F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm
func F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z23lock_update_merge_rightPK11buf_block_tPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23lock_update_merge_rightPK11buf_block_tPKhS1_
func F__Z23lock_update_merge_rightPK11buf_block_tPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t
func F__Z17lock_table_createP12dict_table_tjP5trx_tP9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19lock_table_childrenP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19lock_table_childrenP12dict_table_tP5trx_t
func F__Z19lock_table_childrenP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t
func F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t
func F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t
func F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25lock_unlock_table_autoincP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25lock_unlock_table_autoincP5trx_t
func F__Z25lock_unlock_table_autoincP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z20lock_table_has_locksP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20lock_table_has_locksP12dict_table_t
func F__Z20lock_table_has_locksP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F_ungetc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ungetc
func F_ungetc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ungetwc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ungetwc
func F_ungetwc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___fgetwc_unlocked github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___fgetwc_unlocked
func F___fgetwc_unlocked(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__211__stdoutbufIcEC2EP8_IO_FILEP11__mbstate_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__211__stdoutbufIcEC2EP8_IO_FILEP11__mbstate_t
func F__ZNSt3__211__stdoutbufIcEC2EP8_IO_FILEP11__mbstate_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm
func F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19dict_mem_table_freeP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19dict_mem_table_freeP12dict_table_t
func F__Z19dict_mem_table_freeP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z21dict_mem_index_createP12dict_table_tPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21dict_mem_index_createP12dict_table_tPKcmm
func F__Z21dict_mem_index_createP12dict_table_tPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19dict_mem_index_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19dict_mem_index_freeP12dict_index_t
func F__Z19dict_mem_index_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea7disableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7btr_sea7disableEv
func F__ZN7btr_sea7disableEv(m *base.Module) int32

//go:linkname F__ZN7btr_sea6enableEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7btr_sea6enableEb
func F__ZN7btr_sea6enableEb(m *base.Module, l0 int32)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj
func F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t
func F__Z22btr_root_fseg_validatemRK11buf_block_tRK11fil_space_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb
func F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t
func F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t
func F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t
func F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t
func F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t
func F__ZL23btr_can_merge_with_pageP9btr_cur_tjPP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22btr_index_rec_validateRK10page_cur_tPK12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22btr_index_rec_validateRK10page_cur_tPK12dict_index_tb
func F__Z22btr_index_rec_validateRK10page_cur_tPK12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20btr_validate_report1P12dict_index_tmPK11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20btr_validate_report1P12dict_index_tmPK11buf_block_t
func F__ZL20btr_validate_report1P12dict_index_tmPK11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20btr_validate_report2PK12dict_index_tmPK11buf_block_tS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20btr_validate_report2PK12dict_index_tmPK11buf_block_tS4_
func F__ZL20btr_validate_report2PK12dict_index_tmPK11buf_block_tS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL41btr_page_get_father_node_ptr_for_validatePtP16mem_block_info_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL41btr_page_get_father_node_ptr_for_validatePtP16mem_block_info_tP9btr_cur_tP5mtr_t
func F__ZL41btr_page_get_father_node_ptr_for_validatePtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15fsp_header_initP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fsp_header_initP11fil_space_tjP5mtr_t
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t
func F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t
func F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t
func F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb
func F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22fseg_page_is_allocatedP5mtr_tP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22fseg_page_is_allocatedP5mtr_tP11fil_space_tj
func F__Z22fseg_page_is_allocatedP5mtr_tP11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb
func F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z30fsp_system_tablespace_truncateb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z30fsp_system_tablespace_truncateb
func F__Z30fsp_system_tablespace_truncateb(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv
func F__ZNSt3__25dequeIPh12ut_allocatorIS1_Lb1EEE19__add_back_capacityEv(m *base.Module, l0 int32)

//go:linkname F__ZN11buf_dblwr_t21flush_buffered_writesEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11buf_dblwr_t21flush_buffered_writesEm
func F__ZN11buf_dblwr_t21flush_buffered_writesEm(m *base.Module, l0 int32) int32

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsIhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIhEERS0_RKT_
func F__ZN2ib6loggerlsIhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24fil_crypt_set_thread_cntj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24fil_crypt_set_thread_cntj
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32)

//go:linkname F__Z32fil_space_crypt_close_tablespacePK11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32fil_space_crypt_close_tablespacePK11fil_space_t
func F__Z32fil_space_crypt_close_tablespacePK11fil_space_t(m *base.Module, l0 int32)

//go:linkname F__Z31fil_space_verify_crypt_checksumPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31fil_space_verify_crypt_checksumPKhm
func F__Z31fil_space_verify_crypt_checksumPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo11create_pageEyj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN20fsp_binlog_page_fifo11create_pageEyj
func F__ZN20fsp_binlog_page_fifo11create_pageEyj(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t
func F__ZN20fsp_binlog_page_fifo16release_page_mtrEP21fsp_binlog_page_entryP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo14free_page_listEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20fsp_binlog_page_fifo14free_page_listEy
func F__ZN20fsp_binlog_page_fifo14free_page_listEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS
func F__ZN17ibb_file_oob_refs6removeEyP7LF_PINS(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb
func F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data
func F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fsp_binlog_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fsp_binlog_initv
func F__Z15fsp_binlog_initv(m *base.Module) int32

//go:linkname F__ZL28start_binlog_prealloc_threadv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL28start_binlog_prealloc_threadv
func F__ZL28start_binlog_prealloc_threadv(m *base.Module)

//go:linkname F__ZL19binlog_sync_initialv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19binlog_sync_initialv
func F__ZL19binlog_sync_initialv(m *base.Module)

//go:linkname F__Z19innodb_binlog_closeb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19innodb_binlog_closeb
func F__Z19innodb_binlog_closeb(m *base.Module, l0 int32)

//go:linkname F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y
func F__Z17binlog_gtid_stateP21rpl_binlog_state_baseP5mtr_tRP21fsp_binlog_page_entryRjS6_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t
func F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__26vectorI10log_file_tNS_9allocatorIS1_EEE13shrink_to_fitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorI10log_file_tNS_9allocatorIS1_EEE13shrink_to_fitEv
func F__ZNSt3__26vectorI10log_file_tNS_9allocatorIS1_EEE13shrink_to_fitEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t5clearEv
func F__ZN10recv_sys_t5clearEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t10debug_freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10recv_sys_t10debug_freeEv
func F__ZN10recv_sys_t10debug_freeEv(m *base.Module)

//go:linkname F__ZN11page_recv_t6recs_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11page_recv_t6recs_t5clearEv
func F__ZN11page_recv_t6recs_t5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t5applyEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t5applyEb
func F__ZN10recv_sys_t5applyEb(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t
func F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZN10recv_sys_t14set_corrupt_fsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t14set_corrupt_fsEv
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t
func F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__ZL13recv_scan_logbPKPFN10recv_sys_t16parse_mtr_resultEbE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13recv_scan_logbPKPFN10recv_sys_t16parse_mtr_resultEbE
func F__ZL13recv_scan_logbPKPFN10recv_sys_t16parse_mtr_resultEbE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15log_set_corruptv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_set_corruptv
func F__ZL15log_set_corruptv(m *base.Module)

//go:linkname F__ZL24recv_validate_tablespacebRb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL24recv_validate_tablespacebRb
func F__ZL24recv_validate_tablespacebRb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh
func F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh
func F__ZNK12recv_dblwr_t13validate_pageE9page_id_tyPK11fil_space_tPKhPh(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10fil_node_t26prepare_to_close_or_detachEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10fil_node_t26prepare_to_close_or_detachEv
func F__ZN10fil_node_t26prepare_to_close_or_detachEv(m *base.Module, l0 int32)

//go:linkname F__Z13fil_space_getj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13fil_space_getj
func F__Z13fil_space_getj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11fil_space_t16prepare_acquiredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11fil_space_t16prepare_acquiredEv
func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb
func F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21fil_flush_file_spacesv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_flush_file_spacesv
func F__Z21fil_flush_file_spacesv(m *base.Module)

//go:linkname F__ZN11fil_space_t19acquire_and_prepareEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11fil_space_t19acquire_and_prepareEv
func F__ZN11fil_space_t19acquire_and_prepareEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12fil_system_t6detachEP11fil_space_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12fil_system_t6detachEP11fil_space_tb
func F__ZN12fil_system_t6detachEP11fil_space_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18fil_space_free_lowP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18fil_space_free_lowP11fil_space_t
func F__ZL18fil_space_free_lowP11fil_space_t(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11fil_space_t10read_page0EPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11fil_space_t10read_page0EPKhb
func F__ZN11fil_space_t10read_page0EPKhb(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t4openEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t4openEb
func F__ZN11fil_space_t4openEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z30fil_set_max_space_id_if_biggerj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30fil_set_max_space_id_if_biggerj
func F__Z30fil_set_max_space_id_if_biggerj(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_
func F__ZN5mtr_t11log_file_opE12mfile_type_tjPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11fil_space_t6renameEPKcbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11fil_space_t6renameEPKcbb
func F__ZN11fil_space_t6renameEPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t
func F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20fsp_flags_try_adjustP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20fsp_flags_try_adjustP11fil_space_tj
func F__Z20fsp_flags_try_adjustP11fil_space_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_
func F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15fil_crypt_checkP17fil_space_crypt_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fil_crypt_checkP17fil_space_crypt_tPKc
func F__Z15fil_crypt_checkP17fil_space_crypt_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z33fil_space_for_table_exists_in_memjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z33fil_space_for_table_exists_in_memjj
func F__Z33fil_space_for_table_exists_in_memjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t
func F__ZN11fil_space_t2ioERK9IORequestymPvP10buf_page_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z22os_file_create_tmpfilev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22os_file_create_tmpfilev
func F__Z22os_file_create_tmpfilev(m *base.Module) int32

//go:linkname F__Z14os_file_statusPKcPbP14os_file_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14os_file_statusPKcPbP14os_file_type_t
func F__Z14os_file_statusPKcPbP14os_file_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30os_file_handle_error_cond_exitPKcS0_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30os_file_handle_error_cond_exitPKcS0_bb
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19os_file_delete_funcPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19os_file_delete_funcPKc
func F__Z19os_file_delete_funcPKc(m *base.Module, l0 int32)

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_get_sizei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_get_sizei
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t
func F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z11os_aio_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z11os_aio_initv
func F__Z11os_aio_initv(m *base.Module) int32

//go:linkname F__ZN10buf_pool_t19page_cleaner_wakeupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t19page_cleaner_wakeupEb
func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_
func F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z29buf_flush_update_zip_checksumPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29buf_flush_update_zip_checksumPhm
func F__Z29buf_flush_update_zip_checksumPhm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb
func F__Z26buf_flush_init_for_writingPK11buf_block_tPhPvb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm
func F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t12write_binlogE9page_id_ttPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12write_binlogE9page_id_ttPKvm
func F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10buf_pool_t8LRU_warnEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t8LRU_warnEv
func F__ZN10buf_pool_t8LRU_warnEv(m *base.Module)

//go:linkname F__ZNSt3__26threadC2IRDoFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__26threadC2IRDoFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_
func F__ZNSt3__26threadC2IRDoFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t11commit_fileER11fil_space_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t11commit_fileER11fil_space_tPKc
func F__ZN5mtr_t11commit_fileER11fil_space_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t12x_lock_spaceEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEj
func F__ZN5mtr_t12x_lock_spaceEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t7releaseEPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t7releaseEPKv
func F__ZN5mtr_t7releaseEPKv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9page_lockEP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t9page_lockEP11buf_block_tm
func F__ZN5mtr_t9page_lockEP11buf_block_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t
func F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t4initEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t4initEP11buf_block_t
func F__ZN5mtr_t4initEP11buf_block_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t
func F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z11page_createP11buf_block_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11page_createP11buf_block_tP5mtr_tb
func F__Z11page_createP11buf_block_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t
func F__Z17page_create_emptyP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t6memsetEPK11buf_block_tmmh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t6memsetEPK11buf_block_tmmh
func F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t
func F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t
func F__Z24page_copy_rec_list_startP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17page_rec_validatePKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17page_rec_validatePKhPKt
func F__Z17page_rec_validatePKhPKt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb
func F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t
func F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t
func F__ZL19dict_load_index_lowPhbP16mem_block_info_tPKhP5mtr_tP12dict_table_tPP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh
func F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL25dict_sys_tables_rec_checkPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL25dict_sys_tables_rec_checkPKh
func F__ZL25dict_sys_tables_rec_checkPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_
func F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z20dict_tf_to_fsp_flagsj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20dict_tf_to_fsp_flagsj
func F__Z20dict_tf_to_fsp_flagsj(m *base.Module, l0 int32) int32

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t
func F__ZN10dict_sys_t16prevent_evictionEP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t
func F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11mdl_releaseP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11mdl_releaseP3THDP10MDL_ticket
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_
func F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb
func F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t
func F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_
func F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_
func F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm
func F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc
func F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm
func F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12dict_fs2utf8PKcPcmS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dict_fs2utf8PKcPcmS1_m
func F__Z12dict_fs2utf8PKcPcmS1_m(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL24row_log_table_close_funcP12dict_index_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24row_log_table_close_funcP12dict_index_tmm
func F__ZL24row_log_table_close_funcP12dict_index_tmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12mem_heap_dupP16mem_block_info_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12mem_heap_dupP16mem_block_info_tPKvm
func F__Z12mem_heap_dupP16mem_block_info_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12row_log_freeP9row_log_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12row_log_freeP9row_log_t
func F__Z12row_log_freeP9row_log_t(m *base.Module, l0 int32)

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb
func F__ZL30rec_convert_dtuple_to_rec_compILb0ELb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t
func F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t
func F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z13rec_print_oldP8_IO_FILEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13rec_print_oldP8_IO_FILEPKh
func F__Z13rec_print_oldP8_IO_FILEPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17rec_print_mbr_recP8_IO_FILEPKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17rec_print_mbr_recP8_IO_FILEPKhPKt
func F__Z17rec_print_mbr_recP8_IO_FILEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13rec_print_newP8_IO_FILEPKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13rec_print_newP8_IO_FILEPKhPKt
func F__Z13rec_print_newP8_IO_FILEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt
func F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t
func F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb(m *base.Module) int32

//go:linkname F__ZN5mtr_t7memmoveERK11buf_block_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7memmoveERK11buf_block_tmmm
func F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t
func F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F__ZN15page_hash_latch15write_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15page_hash_latch15write_lock_waitEv
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z21buf_page_is_corruptedbPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21buf_page_is_corruptedbPKhj
func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10buf_pool_t8allocateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10buf_pool_t8allocateEv
func F__ZN10buf_pool_t8allocateEv(m *base.Module) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m *base.Module, l0 int32)

//go:linkname F__Z13buf_page_freeP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z13buf_page_freeP11fil_space_tjP5mtr_t
func F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z16buf_page_try_get9page_id_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_try_get9page_id_tP5mtr_t
func F__Z16buf_page_try_get9page_id_tP5mtr_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZN10buf_page_t13read_completeERK10fil_node_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10buf_page_t13read_completeERK10fil_node_tb
func F__ZN10buf_page_t13read_completeERK10fil_node_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t
func F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t(m *base.Module, l0 int32)

//go:linkname F__ZL38buf_LRU_check_size_of_non_data_objectsv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL38buf_LRU_check_size_of_non_data_objectsv
func F__ZL38buf_LRU_check_size_of_non_data_objectsv(m *base.Module)

//go:linkname F__ZL27buf_LRU_scan_and_free_blockm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27buf_LRU_scan_and_free_blockm
func F__ZL27buf_LRU_scan_and_free_blockm(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL16buf_LRU_old_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16buf_LRU_old_initv
func F__ZL16buf_LRU_old_initv(m *base.Module)

//go:linkname F__ZN10buf_page_tC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_page_tC2ERKS_
func F__ZN10buf_page_tC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj
func F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm
func F__Z21ha_storage_put_memlimP12ha_storage_tPKvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t
func F__ZL28table_cache_create_empty_rowP17i_s_table_cache_tP15trx_i_s_cache_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN17group_commit_lock11set_pendingEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17group_commit_lock11set_pendingEy
func F__ZN17group_commit_lock11set_pendingEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN17group_commit_lock7releaseEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17group_commit_lock7releaseEy
func F__ZN17group_commit_lock7releaseEy(m *base.Module, l0 int32, l1 int64) int64

//go:linkname F__ZN10log_file_t5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10log_file_t5closeEv
func F__ZN10log_file_t5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10log_file_t4readEyN3st_4spanIhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10log_file_t4readEyN3st_4spanIhEE
func F__ZN10log_file_t4readEyN3st_4spanIhEE(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z11log_get_lsnv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11log_get_lsnv
func F__Z11log_get_lsnv(m *base.Module) int64

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__ZL9log_flushy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL9log_flushy
func F__ZL9log_flushy(m *base.Module, l0 int64) int64

//go:linkname F__ZN5log_t16resize_write_bufEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5log_t16resize_write_bufEPKhm
func F__ZN5log_t16resize_write_bufEPKhm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL13log_write_bufPKhmy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13log_write_bufPKhmy
func F__ZL13log_write_bufPKhmy(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24log_buffer_flush_to_diskb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24log_buffer_flush_to_diskb
func F__Z24log_buffer_flush_to_diskb(m *base.Module, l0 int32)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__ZL17ibuf_move_to_nextP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17ibuf_move_to_nextP9btr_cur_tP5mtr_t
func F__ZL17ibuf_move_to_nextP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17ibuf_set_del_markPK8dtuple_tP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17ibuf_set_del_markPK8dtuple_tP11buf_block_tP12dict_index_tP5mtr_t
func F__ZL17ibuf_set_del_markPK8dtuple_tP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19ibuf_upgrade_neededv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19ibuf_upgrade_neededv
func F__Z19ibuf_upgrade_neededv(m *base.Module) int32

//go:linkname F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_2
func F__ZL21page_cur_tuple_insertP10page_cur_tPK8dtuple_tPPtPP16mem_block_info_tmP5mtr_t_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5log_t13resize_renameEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5log_t13resize_renameEv
func F__ZN5log_t13resize_renameEv(m *base.Module) int32

//go:linkname F__Z25srv_undo_tablespaces_initbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25srv_undo_tablespaces_initbP5mtr_t
func F__Z25srv_undo_tablespaces_initbP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18srv_init_abort_lowb7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18srv_init_abort_lowb7dberr_t
func F__ZL18srv_init_abort_lowb7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15create_log_fileby github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15create_log_fileby
func F__ZL15create_log_fileby(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZL25srv_log_rebuild_if_neededv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25srv_log_rebuild_if_neededv
func F__ZL25srv_log_rebuild_if_neededv(m *base.Module) int32

//go:linkname F__ZL24srv_start_periodic_timerRNSt3__210unique_ptrIN5tpool5timerENS_14default_deleteIS2_EEEEPFvPvEi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24srv_start_periodic_timerRNSt3__210unique_ptrIN5tpool5timerENS_14default_deleteIS2_EEEEPFvPvEi
func F__ZL24srv_start_periodic_timerRNSt3__210unique_ptrIN5tpool5timerENS_14default_deleteIS2_EEEEPFvPvEi(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL23srv_open_tmp_tablespaceb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23srv_open_tmp_tablespaceb
func F__ZL23srv_open_tmp_tablespaceb(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE
func F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10dict_sys_t4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t4lockEv
func F__ZN10dict_sys_t4lockEv(m *base.Module)

//go:linkname F__ZL27srv_undo_tablespaces_reinitv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL27srv_undo_tablespaces_reinitv
func F__ZL27srv_undo_tablespaces_reinitv(m *base.Module) int32

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm
func F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE8add_poolEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__Z20trx_free_at_shutdownP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20trx_free_at_shutdownP5trx_t
func F__Z20trx_free_at_shutdownP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z26trx_lists_init_at_db_startv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26trx_lists_init_at_db_startv
func F__Z26trx_lists_init_at_db_startv(m *base.Module) int32

//go:linkname F__ZN13rw_trx_hash_t4findEP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t4findEP5trx_tyb
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE18__assign_with_sizeB8ne200100IPyS5_EEvT_T0_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13rw_trx_hash_t5eraseEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13rw_trx_hash_t5eraseEP5trx_t
func F__ZN13rw_trx_hash_t5eraseEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__Z20trx_commit_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20trx_commit_for_mysqlP5trx_t
func F__Z20trx_commit_for_mysqlP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm
func F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z21trx_recover_for_mysqlP5xid_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21trx_recover_for_mysqlP5xid_tj
func F__Z21trx_recover_for_mysqlP5xid_tj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_
func F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28trx_start_if_not_started_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28trx_start_if_not_started_lowP5trx_tb
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZL23fts_cache_find_wildcardP11fts_query_tPK17fts_index_cache_tPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23fts_cache_find_wildcardP11fts_query_tPK17fts_index_cache_tPK12fts_string_t
func F__ZL23fts_cache_find_wildcardP11fts_query_tPK17fts_index_cache_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm
func F__ZL24fts_query_filter_doc_idsP11fts_query_tPK12fts_string_tP15fts_word_freq_tPK10fts_node_tPvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z30innobase_create_background_thdPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30innobase_create_background_thdPKc
func F__Z30innobase_create_background_thdPKc(m *base.Module, l0 int32) int32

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

//go:linkname F__Z20innobase_format_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20innobase_format_namePcmPKc
func F__Z20innobase_format_namePcmPKc(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN11ha_innobase14build_templateEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase14build_templateEb
func F__ZN11ha_innobase14build_templateEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase21innobase_lock_autoincEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11ha_innobase21innobase_lock_autoincEv
func F__ZN11ha_innobase21innobase_lock_autoincEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function
func F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11ha_innobase13general_fetchEPhjj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11ha_innobase13general_fetchEPhjj
func F__ZN11ha_innobase13general_fetchEPhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19create_table_info_t26create_options_are_invalidEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19create_table_info_t26create_options_are_invalidEv
func F__ZN19create_table_info_t26create_options_are_invalidEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19create_table_info_t19check_table_optionsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19create_table_info_t19check_table_optionsEv
func F__ZN19create_table_info_t19check_table_optionsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19create_table_info_t20innobase_table_flagsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19create_table_info_t20innobase_table_flagsEv
func F__ZN19create_table_info_t20innobase_table_flagsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m
func F__ZNSt3__224__put_character_sequenceB8ne200100IcNS_11char_traitsIcEEEERNS_13basic_ostreamIT_T0_EES7_PKS4_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_
func F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21innobase_rename_tableP5trx_tPKcS2_9rename_fk github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL21innobase_rename_tableP5trx_tPKcS2_9rename_fk
func F__ZL21innobase_rename_tableP5trx_tPKcS2_9rename_fk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m *base.Module) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb
func F__Z19alter_stats_rebuildP12dict_table_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16end_of_statementP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16end_of_statementP5trx_t
func F__ZL16end_of_statementP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL27innodb_monitor_valid_bynamePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL27innodb_monitor_valid_bynamePKc
func F__ZL27innodb_monitor_valid_bynamePKc(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_
func F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24innodb_decryption_failedP3THDP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24innodb_decryption_failedP3THDP12dict_table_t
func F__Z24innodb_decryption_failedP3THDP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F_hp_get_new_block github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_hp_get_new_block
func F_hp_get_new_block(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_hp_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_hp_clear
func F_hp_clear(m *base.Module, l0 int32)

//go:linkname F_hp_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_hp_search
func F_hp_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_hp_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_hp_key_cmp
func F_hp_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_heap_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_heap_rkey
func F_heap_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN12ha_myisammrg4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_myisammrg4infoEj
func F__ZN12ha_myisammrg4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm
func F__ZL26convert_charset_with_errorPK15charset_info_stP6StringRKS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item
func F__ZN24Type_handler_assoc_array26check_subscript_expressionEPK12Type_handlerP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN32Item_splocal_assoc_array_element9set_valueEP3THDP11sp_rcontextPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN32Item_splocal_assoc_array_element9set_valueEP3THDP11sp_rcontextPP4Item
func F__ZN32Item_splocal_assoc_array_element9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item
func F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZNK5Inet49to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Inet49to_stringEPcm
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i
func F__ZNK20Type_collection_inet13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native
func F__ZNK16Type_handler_fbtI5Inet620Type_collection_inetE36character_or_binary_string_to_nativeEP3THDPK6StringP6Native(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZL15send_user_statsP3THDP7st_hashP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15send_user_statsP3THDP7st_hashP5TABLE
func F__ZL15send_user_statsP3THDP7st_hashP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8MDL_lock9Fast_roadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8MDL_lock9Fast_roadD2Ev
func F__ZN8MDL_lock9Fast_roadD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket
func F__ZN11MDL_context21try_acquire_lock_implEP11MDL_requestPP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket
func F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type
func F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11MDL_context14get_lock_ownerEP7MDL_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context14get_lock_ownerEP7MDL_key
func F__ZN11MDL_context14get_lock_ownerEP7MDL_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10JOIN_CACHE4initEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10JOIN_CACHE4initEb
func F__ZN10JOIN_CACHE4initEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10JOIN_CACHE10get_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10JOIN_CACHE10get_recordEv
func F__ZN10JOIN_CACHE10get_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv
func F__ZN17JOIN_CACHE_HASHED15init_hash_tableEv(m *base.Module, l0 int32)

//go:linkname F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_
func F__ZN17JOIN_CACHE_HASHED10key_searchEPhjPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer
func F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate
func F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64

//go:linkname F__Z36convert_join_subqueries_to_semijoinsP4JOIN github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36convert_join_subqueries_to_semijoinsP4JOIN
func F__Z36convert_join_subqueries_to_semijoinsP4JOIN(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex28optimize_constant_subqueriesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex28optimize_constant_subqueriesEv
func F__ZN13st_select_lex28optimize_constant_subqueriesEv(m *base.Module, l0 int32) int32

//go:linkname F__Z36and_new_conditions_to_optimized_condP3THDP4ItemPP10COND_EQUALR4ListIS1_EPNS1_11cond_resultE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z36and_new_conditions_to_optimized_condP3THDP4ItemPP10COND_EQUALR4ListIS1_EPNS1_11cond_resultE
func F__Z36and_new_conditions_to_optimized_condP3THDP4ItemPP10COND_EQUALR4ListIS1_EPNS1_11cond_resultE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE
func F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21setup_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21setup_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE
func F__Z21setup_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE
func F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z40grouping_fields_in_the_in_subq_left_partP3THDP13st_select_lexP4ListI10Field_pairEP8st_order github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z40grouping_fields_in_the_in_subq_left_partP3THDP13st_select_lexP4ListI10Field_pairEP8st_order
func F__Z40grouping_fields_in_the_in_subq_left_partP3THDP13st_select_lexP4ListI10Field_pairEP8st_order(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19engine_option_value4linkEPPS_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19engine_option_value4linkEPPS_S1_
func F__ZN19engine_option_value4linkEPPS_S1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18extend_option_listP3THDP13st_plugin_intbPP19engine_option_valueP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18extend_option_listP3THDP13st_plugin_intbPP19engine_option_valueP25st_ha_create_table_option
func F__Z18extend_option_listP3THDP13st_plugin_intbPP19engine_option_valueP25st_ha_create_table_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root
func F__Z17parse_option_listP3THDPvPP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25parse_engine_part_optionsP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25parse_engine_part_optionsP3THDP5TABLE
func F__Z25parse_engine_part_optionsP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN25Expression_cache_tmptable13disable_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN25Expression_cache_tmptable13disable_cacheEv
func F__ZN25Expression_cache_tmptable13disable_cacheEv(m *base.Module, l0 int32)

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

//go:linkname F__ZN11Json_writer16add_unquoted_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer16add_unquoted_strEPKcm
func F__ZN11Json_writer16add_unquoted_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN21rpl_binlog_state_base4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_base4initEv
func F__ZN21rpl_binlog_state_base4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base12reset_nolockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21rpl_binlog_state_base12reset_nolockEv
func F__ZN21rpl_binlog_state_base12reset_nolockEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_baseD2Ev
func F__ZN21rpl_binlog_state_baseD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN15Gtid_index_base10alloc_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Gtid_index_base10alloc_pageEv
func F__ZN15Gtid_index_base10alloc_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Explain_query8add_nodeEP12Explain_node github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Explain_query8add_nodeEP12Explain_node
func F__ZN13Explain_query8add_nodeEP12Explain_node(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Explain_query12send_explainEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Explain_query12send_explainEP3THDb
func F__ZN13Explain_query12send_explainEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby
func F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN13Explain_query13print_explainEP18select_result_sinkhb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Explain_query13print_explainEP18select_result_sinkhb
func F__ZN13Explain_query13print_explainEP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb
func F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11String_list10append_strEP11st_mem_rootPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11String_list10append_strEP11st_mem_rootPKc
func F__ZN11String_list10append_strEP11st_mem_rootPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20delete_explain_queryP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20delete_explain_queryP3LEX
func F__Z20delete_explain_queryP3LEX(m *base.Module, l0 int32)

//go:linkname F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z24my_timestamp_from_binaryP10my_timevalPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24my_timestamp_from_binaryP10my_timevalPKhj
func F__Z24my_timestamp_from_binaryP10my_timevalPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK6Schema28find_native_function_builderEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK6Schema28find_native_function_builderEP3THDRK25st_mysql_const_lex_string
func F__ZNK6Schema28find_native_function_builderEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv
func F__ZNK38Lex_exact_charset_opt_extended_collate31find_compiled_default_collationEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st
func F__ZN45Lex_exact_charset_extended_collation_attrs_st15merge_collationEP8Sql_usedRK24Charset_collation_map_stRK25Lex_extended_collation_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm
func F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string
func F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK9Timestamp9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Timestamp9to_nativeEP6Nativej
func F__ZNK9Timestamp9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej
func F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4TimeC2EPiPK13st_mysql_timel github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4TimeC2EPiPK13st_mysql_timel
func F__ZN4TimeC2EPiPK13st_mysql_timel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8DatetimeC2EP3THDRK10my_timeval github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8DatetimeC2EP3THDRK10my_timeval
func F__ZN8DatetimeC2EP3THDRK10my_timeval(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t
func F__ZN8DatetimeC2EP3THDPiPK13st_mysql_time16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Datetime19round_or_invalidateEP3THDjPi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Datetime19round_or_invalidateEP3THDjPi
func F__ZN8Datetime19round_or_invalidateEP3THDjPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t
func F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys
func F__ZNK12Type_handler31raise_bad_data_type_for_functorERK15Qualified_identRK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK26Type_handler_string_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK26Type_handler_string_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj
func F__ZNK26Type_handler_string_result31Item_hybrid_func_fix_attributesEP3THDRK25st_mysql_const_lex_stringP30Type_handler_hybrid_field_typeP19Type_all_attributesPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4Item18datetime_precisionEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item18datetime_precisionEP3THD
func F__ZN4Item18datetime_precisionEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2
func F__ZNK12Type_handler43Item_bool_rowready_func2_fix_length_and_decEP3THDP24Item_bool_rowready_func2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8DatetimeC2EP3THDP4Item
func F__ZN8DatetimeC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21wrong_precision_errorjP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21wrong_precision_errorjP4Itemj
func F__ZL21wrong_precision_errorjP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes
func F__ZNK22Type_handler_long_blob20create_typecast_itemEP3THDP4ItemRK20Type_cast_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK24Type_handler_date_common19create_literal_itemEP3THDPKcmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK24Type_handler_date_common19create_literal_itemEP3THDPKcmPK15charset_info_stb
func F__ZNK24Type_handler_date_common19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b
func F__ZL12literal_warnP3THDPK4ItemPKcmPK15charset_info_stPK20st_mysql_time_statusS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb
func F__ZNK31Type_handler_temporal_with_date19create_literal_itemEP3THDPKcmPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10StringPack15rtrimmed_lengthEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10StringPack15rtrimmed_lengthEPKc
func F__ZNK10StringPack15rtrimmed_lengthEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10StringPack4packEPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10StringPack4packEPhPKh
func F__ZNK10StringPack4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE
func F__Z27tdc_remove_referenced_shareP3THDP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__Z26finalize_encryption_pluginPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26finalize_encryption_pluginPv
func F__Z26finalize_encryption_pluginPv(m *base.Module, l0 int32) int32

//go:linkname F_encryption_scheme_decrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_encryption_scheme_decrypt
func F_encryption_scheme_decrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32

//go:linkname F__ZN13st_select_lex40find_common_window_func_partition_fieldsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex40find_common_window_func_partition_fieldsEP3THD
func F__ZN13st_select_lex40find_common_window_func_partition_fieldsEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE
func F__ZN21Partition_read_cursorC2EP3THDP10SQL_I_ListI8st_orderE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex15add_window_funcEP3THDP16Item_window_func github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex15add_window_funcEP3THDP16Item_window_func
func F__ZN13st_select_lex15add_window_funcEP3THDP16Item_window_func(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv
func F__ZN30Frame_range_current_row_bottom18walk_till_non_peerEv(m *base.Module, l0 int32)

//go:linkname F__ZN11With_clause16add_with_elementEP12With_element github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11With_clause16add_with_elementEP12With_element
func F__ZN11With_clause16add_with_elementEP12With_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause
func F__ZN18st_select_lex_unit15set_with_clauseEP11With_clause(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit
func F__ZN12With_element31process_columns_of_derived_unitEP3THDP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12With_element26check_dependencies_in_unitEP18st_select_lex_unitP17st_unit_ctxt_elembPy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12With_element26check_dependencies_in_unitEP18st_select_lex_unitP17st_unit_ctxt_elembPy
func F__ZN12With_element26check_dependencies_in_unitEP18st_select_lex_unitP17st_unit_ctxt_elembPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l
func F__ZN12With_element17set_unparsed_specEP3THDPKcS3_l(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19sequence_definition16check_and_adjustEP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19sequence_definition16check_and_adjustEP3THDbb
func F__ZN19sequence_definition16check_and_adjustEP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb
func F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD20open_temporary_tableEP10TABLE_LIST
func F__ZN3THD20open_temporary_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD21open_temporary_tablesEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD21open_temporary_tablesEP10TABLE_LIST
func F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE
func F__ZN3THD32mark_tmp_table_as_free_for_reuseEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST
func F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18table_value_constr7prepareEP3THDP13st_select_lexP13select_resultP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18table_value_constr7prepareEP3THDP13st_select_lexP13select_resultP18st_select_lex_unit
func F__ZN18table_value_constr7prepareEP3THDP13st_select_lexP13select_resultP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv
func F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL8wrap_tvcP3THDP13st_select_lexS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL8wrap_tvcP3THDP13st_select_lexS2_
func F__ZL8wrap_tvcP3THDP13st_select_lexS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD
func F__ZN4JOIN36transform_in_predicates_into_in_subqEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_join_table21choose_best_splittingEjyPK8POSITIONPy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_join_table21choose_best_splittingEjyPK8POSITIONPy
func F__ZN13st_join_table21choose_best_splittingEjyPK8POSITIONPy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZN5TABLE23best_range_rowid_filterEjddddPd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE23best_range_rowid_filterEjddddPd
func F__ZN5TABLE23best_range_rowid_filterEjddddPd(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 float64, l5 float64, l6 int32) int32

//go:linkname F__ZN11Json_writer14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer14add_table_nameEPK13st_join_table
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15trace_conditionP3THDPKcS2_P4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15trace_conditionP3THDPKcS2_P4ItemS2_
func F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN11Json_writer7add_strEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer7add_strEP4Item
func F__ZN11Json_writer7add_strEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9XID_STATE24check_has_uncommitted_xaEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9XID_STATE24check_has_uncommitted_xaEv
func F__ZNK9XID_STATE24check_has_uncommitted_xaEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN22Json_table_nested_path16init_json_engineEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Json_table_nested_path16init_json_engineEv
func F__ZN22Json_table_nested_path16init_json_engineEv(m *base.Module, l0 int32)

//go:linkname F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_
func F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st
func F__ZN17Json_table_column3setEP3THDNS_9enum_typeERK25st_mysql_const_lex_stringRK45Lex_exact_charset_extended_collation_attrs_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string
func F__ZN22Json_table_nested_path8set_pathEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z31push_table_function_arg_contextP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z31push_table_function_arg_contextP3LEXP11st_mem_root
func F__Z31push_table_function_arg_contextP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z31add_table_function_dependenciesP4ListI10TABLE_LISTEyPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31add_table_function_dependenciesP4ListI10TABLE_LISTEyPb
func F__Z31add_table_function_dependenciesP4ListI10TABLE_LISTEyPb(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm
func F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z17push_warning_safeP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Opt_hints5printEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Opt_hints5printEP3THDP6String
func F__ZN9Opt_hints5printEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name
func F__ZNK8Sql_path7resolveEP3THDP7sp_headP7sp_namePPK10Sp_handlerP23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN8Sql_path10add_schemaEPPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Sql_path10add_schemaEPPcb
func F__ZN8Sql_path10add_schemaEPPcb(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN15Item_hex_hybridC2EP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Item_hex_hybridC2EP3THDPKcm
func F__ZN15Item_hex_hybridC2EP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st
func F__ZN3THD19make_string_literalERK27Lex_string_with_metadata_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string
func F__ZN26Item_user_var_as_out_paramC2EP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_
func F__ZN18Item_sum_nth_valueC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Item_sum_last_valueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Item_sum_last_valueC2EP3THDP4Item
func F__ZN19Item_sum_last_valueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Item_sum_first_valueC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Item_sum_first_valueC2EP3THDP4Item
func F__ZN20Item_sum_first_valueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_sum_ntileC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14Item_sum_ntileC2EP3THDP4Item
func F__ZN14Item_sum_ntileC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN17Item_sum_varianceC2EP3THDP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Item_sum_varianceC2EP3THDP4Itemj
func F__ZN17Item_sum_varianceC2EP3THDP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_sum_stdC2EP3THDP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_sum_stdC2EP3THDP4Itemj
func F__ZN12Item_sum_stdC2EP3THDP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN27Item_func_current_timestampC2EP3THDt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_current_timestampC2EP3THDt
func F__ZN27Item_func_current_timestampC2EP3THDt(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_session_userC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Item_func_session_userC2EP3THD
func F__ZN22Item_func_session_userC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_
func F__ZN16Item_func_insertC2EP3THDP4ItemS3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN22Item_func_current_userC2EP3THDP23Name_resolution_context github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Item_func_current_userC2EP3THDP23Name_resolution_context
func F__ZN22Item_func_current_userC2EP3THDP23Name_resolution_context(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string
func F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_S3_P25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_P25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_P25st_mysql_const_lex_string
func F__ZN17Item_func_to_dateC2EP3THDP4ItemS3_P25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN15Item_func_regexC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Item_func_regexC2EP3THDP4ItemS3_
func F__ZN15Item_func_regexC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b
func F__ZN14Item_func_likeC2EP3THDP4ItemS3_S3_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL6escapeP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL6escapeP3THD
func F__ZL6escapeP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_func_soundexC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_func_soundexC2EP3THDP4Item
func F__ZN17Item_func_soundexC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_func_inC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_func_inC2EP3THDR4ListI4ItemE
func F__ZN12Item_func_inC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb
func F__ZN17Item_func_is_jsonC2EP3THDP4Itembmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN20Item_func_isnotfalseC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Item_func_isnotfalseC2EP3THDP4Item
func F__ZN20Item_func_isnotfalseC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_isfalseC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Item_func_isfalseC2EP3THDP4Item
func F__ZN17Item_func_isfalseC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZN3LEX38add_alter_list_item_convert_to_charsetEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN7sp_head11restore_lexEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head11restore_lexEP3THD
func F__ZN7sp_head11restore_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17sp_assignment_lexC2EP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17sp_assignment_lexC2EP3THDP3LEX
func F__ZN17sp_assignment_lexC2EP3THDP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_expr_lexC2EP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_expr_lexC2EP3THDP3LEX
func F__ZN11sp_expr_lexC2EP3THDP3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value
func F__ZN19sp_instr_hpush_jump13add_conditionEP18sp_condition_value(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13sp_lex_cursorC2EP3THDPK3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13sp_lex_cursorC2EP3THDPK3LEX
func F__ZN13sp_lex_cursorC2EP3THDPK3LEX(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24add_create_index_prepareEP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX24add_create_index_prepareEP11Table_ident
func F__ZN3LEX24add_create_index_prepareEP11Table_ident(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8ORAparseP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z8ORAparseP3THD
func F__Z8ORAparseP3THD(m *base.Module, l0 int32) int32
