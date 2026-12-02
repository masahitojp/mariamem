package p0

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

//go:linkname F___wasi_fd_read github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_read
func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_fd_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_write
func F___wasi_fd_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_path_filestat_get github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wasi_path_filestat_get
func F___wasi_path_filestat_get(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

//go:linkname F___wasi_sock_addr_local github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasi_sock_addr_local
func F___wasi_sock_addr_local(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F___lockfile github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___lockfile
func F___lockfile(m *base.Module, l0 int32) int32

//go:linkname F___unlockfile github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___unlockfile
func F___unlockfile(m *base.Module, l0 int32)

//go:linkname F___lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lock
func F___lock(m *base.Module, l0 int32)

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___letf2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___letf2
func F___letf2(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___lshrti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___lshrti3
func F___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___addtf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___addtf3
func F___addtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_vfprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_vfprintf
func F_vfprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vsnprintf
func F_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_snprintf
func F_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___pthread_mutex_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_mutex_unlock
func F___pthread_mutex_unlock(m *base.Module, l0 int32) int32

//go:linkname F_sched_yield github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sched_yield
func F_sched_yield(m *base.Module)

//go:linkname F___lseek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lseek
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlmalloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dlmalloc
func F_dlmalloc(m *base.Module, l0 int32) int32

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F_strcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strcpy
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_qsort
func F_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F___udivti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___udivti3
func F___udivti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)

//go:linkname F___multi3 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___multi3
func F___multi3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F___wasilibc_nocwd___wasilibc_rmdirat github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasilibc_nocwd___wasilibc_rmdirat
func F___wasilibc_nocwd___wasilibc_rmdirat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wasilibc_find_relpath_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasilibc_find_relpath_alloc
func F___wasilibc_find_relpath_alloc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_stat
func F_stat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_rename
func F_rename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fcntl github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fcntl
func F_fcntl(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fopen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fopen
func F_fopen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fclose
func F_fclose(m *base.Module, l0 int32) int32

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mariamem_init_mark github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mariamem_init_mark
func F_mariamem_init_mark(m *base.Module, l0 int32)

//go:linkname F___wrap_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_pread
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wrap_pwrite
func F___wrap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_ftruncate github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___wrap_ftruncate
func F___wrap_ftruncate(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_posix_memalign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_posix_memalign
func F___wrap_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_routine_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_routine_result
func F_routine_result(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F___abort_message github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___abort_message
func F___abort_message(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv
func F__ZN10__cxxabiv128__aligned_free_with_fallbackEPv(m *base.Module, l0 int32)

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F___cxa_decrement_exception_refcount github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___cxa_decrement_exception_refcount
func F___cxa_decrement_exception_refcount(m *base.Module, l0 int32)

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_increment_exception_refcount github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_increment_exception_refcount
func F___cxa_increment_exception_refcount(m *base.Module, l0 int32)

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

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

//go:linkname F_wmemchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wmemchr
func F_wmemchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___uflow github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___uflow
func F___uflow(m *base.Module, l0 int32) int32

//go:linkname F___shgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___shgetc
func F___shgetc(m *base.Module, l0 int32) int32

//go:linkname F___intscan github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___intscan
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strtol github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtol
func F_strtol(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___divtf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___divtf3
func F___divtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_fmodl github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fmodl
func F_fmodl(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_scanexp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_scanexp
func F_scanexp(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F_mbtowc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mbtowc
func F_mbtowc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wprintf_core github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wprintf_core
func F_wprintf_core(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__221__throw_runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__221__throw_runtime_errorEPKc
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc
func F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE25__init_copy_ctor_externalEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmPKwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_
func F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212system_errorC2ENS_10error_codeERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212system_errorC2ENS_10error_codeERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE
func F__ZNSt3__212system_errorC2ENS_10error_codeERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F___pthread_rwlock_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_rwlock_unlock
func F___pthread_rwlock_unlock(m *base.Module, l0 int32)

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

//go:linkname F__ZNSt13exception_ptraSERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt13exception_ptraSERKS_
func F__ZNSt13exception_ptraSERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__217__assoc_sub_state28set_exception_at_thread_exitESt13exception_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__217__assoc_sub_state28set_exception_at_thread_exitESt13exception_ptr
func F__ZNSt3__217__assoc_sub_state28set_exception_at_thread_exitESt13exception_ptr(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__219__thread_local_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__219__thread_local_dataEv
func F__ZNSt3__219__thread_local_dataEv(m *base.Module) int32

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__215__thread_structC2Ev
func F__ZNSt3__215__thread_structC2Ev(m *base.Module, l0 int32) int32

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

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEERNS_9allocatorIS4_EEE13emplace_frontIJRS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEEENKUlvE_clEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEEENKUlvE_clEv
func F__ZZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEEENKUlvE_clEv(m *base.Module, l0 int32)

//go:linkname F_fputs github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fputs
func F_fputs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pthread_cond_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pthread_cond_init
func F_pthread_cond_init(m *base.Module, l0 int32) int32

//go:linkname F_my_fcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fcvt
func F_my_fcvt(m *base.Module, l0 float64, l1 int32, l2 int32) int32

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_sort_utf32_nopad github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_hash_sort_utf32_nopad
func F_my_hash_sort_utf32_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_coll_lexem_next github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_coll_lexem_next
func F_my_coll_lexem_next(m *base.Module, l0 int32)

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_level_booster_simple_prefix_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_level_booster_simple_prefix_cmp
func F_my_uca_level_booster_simple_prefix_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnncollsp_nchars_onelevel_utf8mb3
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnxfrm_nopad_onelevel_utf8mb3
func F_my_uca_strnxfrm_nopad_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnxfrm_onelevel_utf32
func F_my_uca_strnxfrm_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_strnxfrm_nopad_onelevel_utf32
func F_my_uca_strnxfrm_nopad_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_strnncollsp_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_strnncollsp_onelevel_utf16
func F_my_uca_strnncollsp_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_printf_error github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_printf_error
func F_my_printf_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_convert_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_convert_dirname
func F_convert_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_test_if_hard_path github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_test_if_hard_path
func F_test_if_hard_path(m *base.Module, l0 int32) int32

//go:linkname F_is_prefix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_is_prefix
func F_is_prefix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_readlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_readlink
func F_my_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_symlink
func F_my_symlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_socket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_socket
func F_socket(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unpack_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_filename
func F_unpack_filename(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_delete_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_delete_dynamic
func F_delete_dynamic(m *base.Module, l0 int32)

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

//go:linkname F_my_hash_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hash_element
func F_my_hash_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strxmov github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_strxmov
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_casefold_ujis github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_casefold_ujis
func F_my_casefold_ujis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___get_locale github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___get_locale
func F___get_locale(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_setlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_setlocale
func F_setlocale(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcasecmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_strcasecmp
func F_strcasecmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_closedir github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_closedir
func F_closedir(m *base.Module, l0 int32)

//go:linkname F_my_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_stat
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_open github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_open
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_close github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_close
func F_my_close(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_charset
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_charset_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_charset_by_name
func F_get_charset_by_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_my_xml_scan github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_xml_scan
func F_my_xml_scan(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_xml_leave github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_xml_leave
func F_my_xml_leave(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_xml_enter github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_xml_enter
func F_my_xml_enter(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_wc_to_printable_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_wc_to_printable_ex
func F_my_wc_to_printable_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_my_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_vsnprintf
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_fprintf
func F_my_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_aes_crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_aes_crypt
func F_my_aes_crypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_BufferLoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BufferLoadCRL
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_IsAtLeastTLSv1_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_IsAtLeastTLSv1_2
func F_IsAtLeastTLSv1_2(m *base.Module, l0 int32) int32

//go:linkname F_InitSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL_Ctx
func F_InitSSL_Ctx(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL_Ctx
func F_FreeSSL_Ctx(m *base.Module, l0 int32)

//go:linkname F_AllocateCtxSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocateCtxSuites
func F_AllocateCtxSuites(m *base.Module, l0 int32) int32

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_DhAgree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DhAgree
func F_DhAgree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Free_HS_Hashes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_Free_HS_Hashes
func F_Free_HS_Hashes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_AllocKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocKey
func F_AllocKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeKeyExchange github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeKeyExchange
func F_FreeKeyExchange(m *base.Module, l0 int32)

//go:linkname F_LowResTimer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_LowResTimer
func F_LowResTimer(m *base.Module) int32

//go:linkname F_HashRaw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_HashRaw
func F_HashRaw(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_GrowInputBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GrowInputBuffer
func F_GrowInputBuffer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_CopyDecodedToX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_CopyDecodedToX509
func F_CopyDecodedToX509(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DoServerHello github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_DoServerHello
func F_DoServerHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_BuildMessage github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildMessage
func F_BuildMessage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_ERR_reason_error_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ERR_reason_error_string
func F_wolfSSL_ERR_reason_error_string(m *base.Module, l0 int32) int32

//go:linkname F_DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DhSetKey
func F_DhSetKey(m *base.Module, l0 int32) int32

//go:linkname F_GetCipherSpec github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_GetCipherSpec
func F_GetCipherSpec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SetKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_SetKeys
func F_SetKeys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_DeriveKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DeriveKeys
func F_DeriveKeys(m *base.Module, l0 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_Push github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_Push
func F_TLSX_Push(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_UseSupportedCurve
func F_TLSX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_KeyShare_GenKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_GenKey
func F_TLSX_KeyShare_GenKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_SetSupported github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_KeyShare_SetSupported
func F_TLSX_KeyShare_SetSupported(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_Setup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_Setup
func F_TLSX_KeyShare_Setup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_ParseVersion github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_ParseVersion
func F_TLSX_ParseVersion(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TLSX_Parse github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Parse
func F_TLSX_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfTLSv1_client_method_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfTLSv1_client_method_ex
func F_wolfTLSv1_client_method_ex(m *base.Module, l0 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F___fseeko_unlocked github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___fseeko_unlocked
func F___fseeko_unlocked(m *base.Module, l0 int32)

//go:linkname F___fseeko github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___fseeko
func F___fseeko(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wolfSSL_EVP_CipherInit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherInit
func F_wolfSSL_EVP_CipherInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_CTX_free
func F_wolfSSL_EVP_PKEY_CTX_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EVP_PKEY_free
func F_wolfSSL_EVP_PKEY_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_free
func F_wolfSSL_RSA_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EVP_PKEY_CTX_new_id github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_PKEY_CTX_new_id
func F_wolfSSL_EVP_PKEY_CTX_new_id(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_ec_point_external_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_external_set
func F_ec_point_external_set(m *base.Module, l0 int32) int32

//go:linkname F_SetRsaInternal github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_SetRsaInternal
func F_SetRsaInternal(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_keygen github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_PKEY_keygen
func F_wolfSSL_EVP_PKEY_keygen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_To_Der_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_To_Der_ex
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_DH_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_DH_new
func F_wolfSSL_DH_new(m *base.Module) int32

//go:linkname F_wolfSSL_RSA_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_new_ex
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_NIDToEccEnum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_NIDToEccEnum
func F_NIDToEccEnum(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BN_bin2bn github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BN_bin2bn
func F_wolfSSL_BN_bin2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_MD_CTX_copy_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_EVP_MD_CTX_copy_ex
func F_wolfSSL_EVP_MD_CTX_copy_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_MD5_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_MD5_Init
func F_wolfSSL_MD5_Init(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_MD5_Update github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_MD5_Update
func F_wolfSSL_MD5_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_PKEY_print_public github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EVP_PKEY_print_public
func F_wolfSSL_EVP_PKEY_print_public(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_MD5_Final github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_MD5_Final
func F_wolfSSL_MD5_Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CertManagerLoadCABufferType github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CertManagerLoadCABufferType
func F_wolfSSL_CertManagerLoadCABufferType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wolfSSL_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_Init
func F_wolfSSL_Init(m *base.Module) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_CTX_load_verify_locations_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_CTX_load_verify_locations_ex
func F_wolfSSL_CTX_load_verify_locations_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_get_session github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_get_session
func F_wolfSSL_get_session(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_GetSessionClient github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_GetSessionClient
func F_wolfSSL_GetSessionClient(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_new_file github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new_file
func F_wolfSSL_BIO_new_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_INTEGER_new github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ASN1_INTEGER_new
func F_wolfSSL_ASN1_INTEGER_new(m *base.Module) int32

//go:linkname F_wolfSSL_ASN1_OBJECT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_OBJECT_free
func F_wolfSSL_ASN1_OBJECT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_OBJECT_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_ASN1_OBJECT_dup
func F_wolfSSL_ASN1_OBJECT_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2txt github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_OBJ_obj2txt
func F_wolfSSL_OBJ_obj2txt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_obj2nid github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_OBJ_obj2nid
func F_wolfSSL_OBJ_obj2nid(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_copy
func F_wolfSSL_ASN1_STRING_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_STRING_dup
func F_wolfSSL_ASN1_STRING_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_TYPE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_ASN1_TYPE_free
func F_wolfSSL_ASN1_TYPE_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_asn1_type_free_value github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfssl_asn1_type_free_value
func F_wolfssl_asn1_type_free_value(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_BIO_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_read
func F_wolfSSL_BIO_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_read_file github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_read_file
func F_wolfssl_read_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_i2d_ECPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_i2d_ECPrivateKey
func F_wolfSSL_i2d_ECPrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_write_mem_ECPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_PEM_write_mem_ECPrivateKey
func F_wolfSSL_PEM_write_mem_ECPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_PEM_write_bio_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_PEM_write_bio_PUBKEY
func F_wolfSSL_PEM_write_bio_PUBKEY(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_write_bio_PrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_PEM_write_bio_PrivateKey
func F_wolfSSL_PEM_write_bio_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wolfSSL_PEM_read_bio_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_PEM_read_bio_PUBKEY
func F_wolfSSL_PEM_read_bio_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_d2i_PUBKEY github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_d2i_PUBKEY
func F_wolfSSL_d2i_PUBKEY(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_PEM_read_bio_PrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_PEM_read_bio_PrivateKey
func F_wolfSSL_PEM_read_bio_PrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_d2i_evp_pkey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2i_evp_pkey
func F_d2i_evp_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_new
func F_wolfSSL_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_free
func F_wolfSSL_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_negotiate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_negotiate
func F_wolfSSL_negotiate(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_connect
func F_wolfSSL_connect(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_shutdown github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_shutdown
func F_wolfSSL_shutdown(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_clear github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_clear
func F_wolfSSL_clear(m *base.Module, l0 int32) int32

//go:linkname F_ws_ctx_ssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ws_ctx_ssl_set_tmp_dh
func F_ws_ctx_ssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_parse_cipher_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_parse_cipher_list
func F_wolfSSL_parse_cipher_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_set_options github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_set_options
func F_wolfSSL_set_options(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_curve_is_disabled github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_curve_is_disabled
func F_wolfSSL_curve_is_disabled(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_get_ext_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_X509_get_ext_count
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_get0_extensions github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_get0_extensions
func F_wolfSSL_X509_get0_extensions(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_set_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_X509_set_ext
func F_wolfSSL_X509_set_ext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_load_certificate_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_load_certificate_file
func F_wolfSSL_X509_load_certificate_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_get_pubkey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_get_pubkey
func F_wolfSSL_X509_get_pubkey(m *base.Module, l0 int32) int32

//go:linkname F_X509PrintSerial_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_X509PrintSerial_ex
func F_X509PrintSerial_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_X509PrintSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_X509PrintSignature
func F_X509PrintSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_NAME_print_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_NAME_print_ex
func F_wolfSSL_X509_NAME_print_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_STORE_add_cert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_X509_STORE_add_cert
func F_wolfSSL_X509_STORE_add_cert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_d2i_X509_CRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_X509_CRL
func F_wolfSSL_d2i_X509_CRL(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_NAME_ENTRY_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_NAME_ENTRY_new
func F_wolfSSL_X509_NAME_ENTRY_new(m *base.Module) int32

//go:linkname F_x509_aia_append_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_x509_aia_append_string
func F_x509_aia_append_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_X509StoreLoadFile github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_X509StoreLoadFile
func F_X509StoreLoadFile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BuildTls13Message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildTls13Message
func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_RestartHandshakeHash github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_RestartHandshakeHash
func F_RestartHandshakeHash(m *base.Module, l0 int32) int32

//go:linkname F_Tls13UpdateKeys github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_Tls13UpdateKeys
func F_Tls13UpdateKeys(m *base.Module, l0 int32) int32

//go:linkname F_wc_AesSetKeyLocal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesSetKeyLocal
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AesEncrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesEncrypt_C
func F_AesEncrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_AesDecrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesDecrypt_C
func F_AesDecrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCtrEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesCtrEncrypt
func F_wc_AesCtrEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesGcmEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AesGcmEncrypt
func F_wc_AesGcmEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_AesGcmDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_AesGcmDecrypt
func F_wc_AesGcmDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetASN_Items
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetASN_Items
func F_GetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_OidFromId github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_OidFromId
func F_OidFromId(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_GetASNHeader_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetASNHeader_ex
func F_GetASNHeader_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SetAlgoIDImpl github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SetAlgoIDImpl
func F_SetAlgoIDImpl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TraditionalEnc_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TraditionalEnc_ex
func F_TraditionalEnc_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_EncryptPKCS8Key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_EncryptPKCS8Key_ex
func F_wc_EncryptPKCS8Key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_DecryptContent github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DecryptContent
func F_DecryptContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_FreeSignatureCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeSignatureCtx
func F_FreeSignatureCtx(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetTimeString github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_GetTimeString
func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetFormattedTime github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetFormattedTime
func F_GetFormattedTime(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ConfirmSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ConfirmSignature
func F_ConfirmSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_FreeSignerTable github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_FreeSignerTable
func F_FreeSignerTable(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_FreeSignerTableType github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_FreeSignerTableType
func F_FreeSignerTableType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_PemCertToDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_PemCertToDer_ex
func F_wc_PemCertToDer_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_eccToPKCS8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_eccToPKCS8
func F_eccToPKCS8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_MatchUriNameConstraint github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_MatchUriNameConstraint
func F_MatchUriNameConstraint(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_Base64_Decode github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Base64_Decode
func F_Base64_Decode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Des_CbcEncrypt
func F_wc_Des_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ecc_projective_add_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ecc_projective_add_point
func F__ecc_projective_add_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ecc_map_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ecc_map_ex
func F_ecc_map_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_mulmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_mulmod_ex
func F_wc_ecc_mulmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_ecc_mulmod_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_mulmod_ex2
func F_wc_ecc_mulmod_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ecc_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_mulmod
func F_wc_ecc_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_new_point github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_new_point
func F_wc_ecc_new_point(m *base.Module) int32

//go:linkname F_wc_ecc_del_point github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_del_point
func F_wc_ecc_del_point(m *base.Module, l0 int32)

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_cmp_point github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_cmp_point
func F_wc_ecc_cmp_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_shared_secret github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_shared_secret
func F_wc_ecc_shared_secret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_curve_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_curve_free
func F_wc_ecc_curve_free(m *base.Module, l0 int32)

//go:linkname F_wc_ecc_point_is_on_curve github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_point_is_on_curve
func F_wc_ecc_point_is_on_curve(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ecc_make_pub_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ecc_make_pub_ex
func F_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_make_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_make_key_ex
func F_wc_ecc_make_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_verify_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_verify_hash
func F_wc_ecc_verify_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_import_x963_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_import_x963_ex2
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_size
func F_wc_ecc_size(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_sign_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ed25519_sign_msg_ex
func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_check_key
func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_GetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_GetErrorString
func F_wc_GetErrorString(m *base.Module, l0 int32) int32

//go:linkname F_fe_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_fe_1
func F_fe_1(m *base.Module, l0 int32)

//go:linkname F_fe_sq github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fe_sq
func F_fe_sq(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_frombytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_frombytes
func F_fe_frombytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_mul github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fe_mul
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_HmacKeyHashUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HmacKeyHashUpdate
func F_HmacKeyHashUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_LoggingCleanup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_LoggingCleanup
func F_wc_LoggingCleanup(m *base.Module) int32

//go:linkname F_wc_ClearErrorNodes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ClearErrorNodes
func F_wc_ClearErrorNodes(m *base.Module)

//go:linkname F_wc_GetErrorNodeErr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_GetErrorNodeErr
func F_wc_GetErrorNodeErr(m *base.Module) int32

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

//go:linkname F_wc_Md5GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Md5GetHash
func F_wc_Md5GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PKCS12_free
func F_wc_PKCS12_free(m *base.Module, l0 int32)

//go:linkname F_wc_d2i_PKCS12 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_d2i_PKCS12
func F_wc_d2i_PKCS12(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_FreeCertList github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_FreeCertList
func F_wc_FreeCertList(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_PKCS12_create github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_PKCS12_create
func F_wc_PKCS12_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_Hash_df github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Hash_df
func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_rng_new github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_rng_new
func F_wc_rng_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_wc_RsaPad_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_RsaPad_ex
func F_wc_RsaPad_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_wc_RsaFunction_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaFunction_ex
func F_wc_RsaFunction_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_RsaPublicEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_RsaPublicEncrypt
func F_wc_RsaPublicEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_RsaSSL_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_RsaSSL_Sign
func F_wc_RsaSSL_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_InitSha_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha_ex
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha
func F_wc_InitSha(m *base.Module, l0 int32) int32

//go:linkname F_wc_ShaGetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ShaGetHash
func F_wc_ShaGetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha256Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha256Update
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_Sha256Final
func F_Sha256Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha256GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha256GetHash
func F_wc_Sha256GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Update
func F_wc_Sha512Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Sha512Final github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Sha512Final
func F_Sha512Final(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha512Transform github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Transform
func F_wc_Sha512Transform(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha384GetHash github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha384GetHash
func F_wc_Sha384GetHash(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ReadDirFirst github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ReadDirFirst
func F_wc_ReadDirFirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ReadDirNext github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ReadDirNext
func F_wc_ReadDirNext(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_HashGetDigestSize github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_HashGetDigestSize
func F_wc_HashGetDigestSize(m *base.Module, l0 int32) int32

//go:linkname F_wc_Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Hash_ex
func F_wc_Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_Md5Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash_ex
func F_wc_Md5Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ShaHash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ShaHash_ex
func F_wc_ShaHash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha224Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Sha224Hash_ex
func F_wc_Sha224Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha256Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Sha256Hash_ex
func F_wc_Sha256Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha384Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha384Hash_ex
func F_wc_Sha384Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha512Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Sha512Hash_ex
func F_wc_Sha512Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha512_224Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_Sha512_224Hash_ex
func F_wc_Sha512_224Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Sha512_256Hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha512_256Hash_ex
func F_wc_Sha512_256Hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_export_int github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_export_int
func F_wc_export_int(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_PRF github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_PRF
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_PRF_TLSv1 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_PRF_TLSv1
func F_wc_PRF_TLSv1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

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

//go:linkname F__sp_mulmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__sp_mulmod
func F__sp_mulmod(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sp_invmod github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_invmod
func F_sp_invmod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_mont_norm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_mont_norm
func F_sp_mont_norm(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_sp_prime_miller_rabin github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_prime_miller_rabin
func F_sp_prime_miller_rabin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_3072_sqr_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sqr_56
func F_sp_3072_sqr_56(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_3072_mont_reduce_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_mont_reduce_56
func F_sp_3072_mont_reduce_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_mul_28 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_mul_28
func F_sp_3072_mul_28(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mul_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_4096_mul_81
func F_sp_4096_mul_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mod_exp_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mod_exp_81
func F_sp_4096_mod_exp_81(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_sp_4096_mod_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mod_81
func F_sp_4096_mod_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_json_string_compare github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_string_compare
func F_json_string_compare(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_get_path_next github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_get_path_next
func F_json_get_path_next(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_puts github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_puts
func F_puts(m *base.Module, l0 int32)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_warn_deprecated github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_warn_deprecated
func F_warn_deprecated(m *base.Module, l0 int32)

//go:linkname F_my_getopt_init_one_value github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_getopt_init_one_value
func F_my_getopt_init_one_value(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_setval github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_setval
func F_setval(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_findopt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_findopt
func F_findopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_multi_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_multi_malloc
func F_my_multi_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_write github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_write
func F_my_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_chsize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_chsize
func F_my_chsize(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F_my_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_delete
func F_my_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_close_cached_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_close_cached_file
func F_close_cached_file(m *base.Module, l0 int32)

//go:linkname F_init_io_cache_ext github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_init_io_cache_ext
func F_init_io_cache_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) int32

//go:linkname F__my_b_cache_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__my_b_cache_write
func F__my_b_cache_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_end_slave_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_end_slave_io_cache
func F_end_slave_io_cache(m *base.Module, l0 int32)

//go:linkname F_my_b_flush_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_b_flush_io_cache
func F_my_b_flush_io_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__my_b_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__my_b_read
func F__my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__my_b_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_write
func F__my_b_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_remove_io_thread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_remove_io_thread
func F_remove_io_thread(m *base.Module, l0 int32)

//go:linkname F__my_b_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__my_b_get
func F__my_b_get(m *base.Module, l0 int32) int32

//go:linkname F_my_b_safe_write github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_b_safe_write
func F_my_b_safe_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_tree_search github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_search
func F_tree_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_init_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_init_key_cache
func F_init_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_end_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_end_key_cache
func F_end_key_cache(m *base.Module, l0 int32)

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_simple_key_cache_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_simple_key_cache_insert
func F_simple_key_cache_insert(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_flush_key_blocks_int github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_flush_key_blocks_int
func F_flush_key_blocks_int(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_new
func F__mi_new(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_search
func F__mi_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_kpointer
func F__mi_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__mi_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_dpointer
func F__mi_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__mi_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_search_next
func F__mi_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__mi_search_first github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_search_first
func F__mi_search_first(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_queue
func F_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_delete_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_queue
func F_delete_queue(m *base.Module, l0 int32)

//go:linkname F_queue_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_queue_insert
func F_queue_insert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_queue_remove github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_queue_remove
func F_queue_remove(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__downheap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__downheap
func F__downheap(m *base.Module, l0 int32, l1 int32)

//go:linkname F__mi_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_make_key
func F__mi_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_mi_check_index_tuple_real github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_check_index_tuple_real
func F_mi_check_index_tuple_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_unique_comp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_unique_comp
func F_mi_unique_comp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_dynmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_dynmap_file
func F_mi_dynmap_file(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_mi_munmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_munmap_file
func F_mi_munmap_file(m *base.Module, l0 int32)

//go:linkname F__mi_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_rec_pack
func F__mi_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_update_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_update_dynamic_record_1
func F_update_dynamic_record_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_write
func F_mi_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_ck_write
func F__mi_ck_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_w_search_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_w_search_1
func F_w_search_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F__mi_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__mi_enlarge_root
func F__mi_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_delete
func F_mi_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_ck_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_ck_delete
func F__mi_ck_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_ft_add github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_ft_add
func F__mi_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__mi_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_ft_del
func F__mi_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_ft_simple_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ft_simple_get_word
func F_ft_simple_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wake_up_waiters github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wake_up_waiters
func F_wake_up_waiters(m *base.Module, l0 int32)

//go:linkname F_rtree_find_req github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_rtree_find_req
func F_rtree_find_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_rtree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_rtree_insert
func F_rtree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_open_datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_open_datafile
func F_mi_open_datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_state_info_write
func F_mi_state_info_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_yield_and_check_if_killed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_yield_and_check_if_killed
func F_mi_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_print_key
func F__mi_print_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_redel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_redel
func F_my_redel(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_b_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_b_pread
func F_my_b_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F_my_b_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_gets
func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_write_key_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_write_key_1
func F_write_key_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_merge_many_buff_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_merge_many_buff_1
func F_merge_many_buff_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_merge_buffers_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_merge_buffers_1
func F_merge_buffers_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_b_read github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_b_read
func F_my_b_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fn_same github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fn_same
func F_fn_same(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_rlast github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rlast
func F_mi_rlast(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_chk_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_chk_key
func F_chk_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_filecopy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_filecopy
func F_filecopy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_sort_get_next_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_get_next_record_1
func F_sort_get_next_record_1(m *base.Module, l0 int32) int32

//go:linkname F_sort_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_write_record
func F_sort_write_record(m *base.Module, l0 int32) int32

//go:linkname F_write_data_suffix github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_write_data_suffix
func F_write_data_suffix(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_replace_data_file github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_replace_data_file
func F_replace_data_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_drop_all_indexes github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_drop_all_indexes
func F_mi_drop_all_indexes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sort_one_index_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sort_one_index_1
func F_sort_one_index_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_sort_ft_buf_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sort_ft_buf_flush
func F_sort_ft_buf_flush(m *base.Module, l0 int32) int32

//go:linkname F_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_update_state_info
func F_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_rrnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rrnd
func F_mi_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_mi_rfirst github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_rfirst
func F_mi_rfirst(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_panic github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_panic
func F_mi_panic(m *base.Module, l0 int32) int32

//go:linkname F_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_killed_ptr
func F_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_check_print_info
func F_mi_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_check_print_warning
func F_mi_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9ha_myisam4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9ha_myisam4infoEj
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_lf_dynarray_init github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_lf_dynarray_init
func F_lf_dynarray_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_recursive_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_recursive_iterate
func F_recursive_iterate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_hash_delete
func F_lf_hash_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FT_WORD_cmp_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FT_WORD_cmp_2
func F_FT_WORD_cmp_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_ftparser_call_deinitializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_deinitializer
func F_maria_ftparser_call_deinitializer(m *base.Module, l0 int32)

//go:linkname F_trnman_end_trn github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_trnman_end_trn
func F_trnman_end_trn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wqueue_unlink_from_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wqueue_unlink_from_queue
func F_wqueue_unlink_from_queue(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wqueue_release_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wqueue_release_queue
func F_wqueue_release_queue(m *base.Module, l0 int32)

//go:linkname F_make_lock_and_pin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_make_lock_and_pin
func F_make_lock_and_pin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unreg_request_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unreg_request_2
func F_unreg_request_2(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_unlink_hash_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_unlink_hash_2
func F_unlink_hash_2(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_delete_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_pagecache_delete_pages
func F_pagecache_delete_pages(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_pagecache_write_part github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pagecache_write_part
func F_pagecache_write_part(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32

//go:linkname F_pagecache_file_set_null_hooks github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_pagecache_file_set_null_hooks
func F_pagecache_file_set_null_hooks(m *base.Module, l0 int32)

//go:linkname F__ma_unmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_unmap_file
func F__ma_unmap_file(m *base.Module, l0 int32)

//go:linkname F_free_maria_share github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_free_maria_share
func F_free_maria_share(m *base.Module, l0 int32)

//go:linkname F__ma_remove_not_visible_states_with_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_remove_not_visible_states_with_lock
func F__ma_remove_not_visible_states_with_lock(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_reset_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_reset_state
func F__ma_reset_state(m *base.Module, l0 int32)

//go:linkname F__ma_reset_history github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_reset_history
func F__ma_reset_history(m *base.Module, l0 int32)

//go:linkname F__ma_set_share_data_file_length github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_share_data_file_length
func F__ma_set_share_data_file_length(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_find_head github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_find_head
func F_find_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_allocate_blobs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_allocate_blobs
func F_allocate_blobs(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_write_rest_of_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_write_rest_of_head
func F_write_rest_of_head(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_change_bitmap_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_change_bitmap_page
func F__ma_change_bitmap_page(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_reset_full_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_reset_full_page_bits
func F__ma_bitmap_reset_full_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_set_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_set_page_bits
func F_set_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_kpointer
func F__ma_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_dpointer
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ck_write
func F__ma_ck_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_write_clr github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_clr
func F__ma_write_clr(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_maria_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_delete_all_rows
func F_maria_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_calc_record_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_calc_record_size
func F_calc_record_size(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_get_head_or_tail_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_head_or_tail_page
func F_get_head_or_tail_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_delete_head_or_tail github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_delete_head_or_tail
func F_delete_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_extend_area_on_page github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_extend_area_on_page
func F_extend_area_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_free_full_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_free_full_pages
func F_free_full_pages(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_get_rowpos_in_head_or_tail_page github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_rowpos_in_head_or_tail_page
func F_get_rowpos_in_head_or_tail_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_write_full_pages github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_write_full_pages
func F_write_full_pages(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_translog_get_last_page_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_get_last_page_addr
func F_translog_get_last_page_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_get_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_get_page
func F_translog_get_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_create_new_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_create_new_file
func F_translog_create_new_file(m *base.Module) int32

//go:linkname F_translog_get_next_chunk github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_get_next_chunk
func F_translog_get_next_chunk(m *base.Module, l0 int32) int32

//go:linkname F_translog_read_record_header_from_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_read_record_header_from_buffer
func F_translog_read_record_header_from_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_finish_page github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_translog_finish_page
func F_translog_finish_page(m *base.Module, l0 int32, l1 int32)

//go:linkname F_translog_buffer_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_buffer_flush
func F_translog_buffer_flush(m *base.Module, l0 int32) int32

//go:linkname F_translog_page_next github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_page_next
func F_translog_page_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_set_lsn_for_files github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_set_lsn_for_files
func F_translog_set_lsn_for_files(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_translog_advance_pointer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_advance_pointer
func F_translog_advance_pointer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_write_variable_record_chunk2_page github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_translog_write_variable_record_chunk2_page
func F_translog_write_variable_record_chunk2_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_write_variable_record_chunk3_page github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_write_variable_record_chunk3_page
func F_translog_write_variable_record_chunk3_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_flush_buffers github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_translog_flush_buffers
func F_translog_flush_buffers(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_translog_sync_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_sync_files
func F_translog_sync_files(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_initialize_data_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_initialize_data_file
func F__ma_initialize_data_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_update_state_lsns github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_update_state_lsns
func F__ma_update_state_lsns(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_maria_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_lock_database
func F_maria_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_decrement_open_count github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_decrement_open_count
func F__ma_decrement_open_count(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ma_encrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ma_encrypt
func F_ma_encrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32

//go:linkname F_maria_scan_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_scan_init
func F_maria_scan_init(m *base.Module, l0 int32) int32

//go:linkname F_maria_scan_end github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_scan_end
func F_maria_scan_end(m *base.Module, l0 int32)

//go:linkname F_maria_open github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_open
func F_maria_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_open_datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_open_datafile
func F__ma_open_datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_alloc_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_alloc_buffer
func F__ma_alloc_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_state_info_write_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_state_info_write_sub
func F__ma_state_info_write_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_set_data_pagecache_callbacks github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_set_data_pagecache_callbacks
func F__ma_set_data_pagecache_callbacks(m *base.Module, l0 int32, l1 int32)

//go:linkname F_maria_enable_indexes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_enable_indexes
func F_maria_enable_indexes(m *base.Module, l0 int32) int32

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_sync_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_sync_table_files
func F__ma_sync_table_files(m *base.Module, l0 int32) int32

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F_ma_checkpoint_execute github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ma_checkpoint_execute
func F_ma_checkpoint_execute(m *base.Module) int32

//go:linkname F_maria_delete_table github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_delete_table
func F_maria_delete_table(m *base.Module, l0 int32) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ma_tmp_disable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_tmp_disable_logging_for_table
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_write_key_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_write_key_2
func F_write_key_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_merge_many_buff_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_merge_many_buff_2
func F_merge_many_buff_2(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_chk_index_down_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_chk_index_down_2
func F_chk_index_down_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_maria_repair github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_repair
func F_maria_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_initialize_variables_for_repair github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_initialize_variables_for_repair
func F_initialize_variables_for_repair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_sort_ft_buf_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_sort_ft_buf_flush
func F__ma_sort_ft_buf_flush(m *base.Module, l0 int32) int32

//go:linkname F_maria_repair_parallel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_repair_parallel
func F_maria_repair_parallel(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_flush_pending_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_flush_pending_blocks
func F__ma_flush_pending_blocks(m *base.Module, l0 int32) int32

//go:linkname F_maria_panic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_panic
func F_maria_panic(m *base.Module, l0 int32) int32

//go:linkname F__ma_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_killed_ptr
func F__ma_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ma_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_check_print_warning
func F__ma_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN8ha_maria15implicit_commitEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8ha_maria15implicit_commitEP3THDb
func F__ZN8ha_maria15implicit_commitEP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPaLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPaLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPaLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_thr_timer_end github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_thr_timer_end
func F_thr_timer_end(m *base.Module, l0 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__Z15set_current_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15set_current_thdP3THD
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN19Sql_condition_itemsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Sql_condition_itemsD2Ev
func F__ZN19Sql_condition_itemsD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN13Sql_conditionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Sql_conditionD2Ev
func F__ZN13Sql_conditionD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z19is_secure_file_pathPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19is_secure_file_pathPc
func F__Z19is_secure_file_pathPc(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_strspn github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strspn
func F_strspn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getnameinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_getnameinfo
func F_getnameinfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_bind github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_bind
func F_bind(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_handle_ssl_io_error github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_handle_ssl_io_error
func F_handle_ssl_io_error(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_vio_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_vio_delete
func F_vio_delete(m *base.Module, l0 int32)

//go:linkname F_calc_days_in_year github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_calc_days_in_year
func F_calc_days_in_year(m *base.Module, l0 int32) int32

//go:linkname F_fmt_usec github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fmt_usec
func F_fmt_usec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_time_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_time_to_str
func F_my_time_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_datetime_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_datetime_to_str
func F_my_datetime_to_str(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_getsockname github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getsockname
func F_getsockname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_cli_safe_read_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_cli_safe_read_reallen
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_free_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_free_rows
func F_free_rows(m *base.Module, l0 int32)

//go:linkname F_unpack_fields github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_fields
func F_unpack_fields(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_client_mpvio_write_packet github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_client_mpvio_write_packet
func F_client_mpvio_write_packet(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_fetch_row github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_fetch_row
func F_mysql_fetch_row(m *base.Module, l0 int32) int32

//go:linkname F_strcspn github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strcspn
func F_strcspn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_make_scrambled_password_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_make_scrambled_password_1
func F_my_make_scrambled_password_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_decimal_is_zero github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal_is_zero
func F_decimal_is_zero(m *base.Module, l0 int32) int32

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

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Field24check_assignability_fromEPK12Type_handlerb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field24check_assignability_fromEPK12Type_handlerb
func F__ZNK5Field24check_assignability_fromEPK12Type_handlerb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_
func F__ZN9Field_num40check_edom_and_important_data_truncationEPKcbPK15charset_info_stS1_mS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK5Field11set_warningEji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field11set_warningEji
func F__ZNK5Field11set_warningEji(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi
func F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64

//go:linkname F__ZN5Field15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field15make_send_fieldEP10Send_field
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Temporal9Warn_pushD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal9Warn_pushD2Ev
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Field_int17val_str_from_longEP6Stringjil github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Field_int17val_str_from_longEP6Stringjil
func F__ZN9Field_int17val_str_from_longEP6Stringjil(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12Field_double5storeEd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Field_double5storeEd
func F__ZN12Field_double5storeEd(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK20Field_datetime_hires8get_TIMEEP13st_mysql_timePKh11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK20Field_datetime_hires8get_TIMEEP13st_mysql_timePKh11date_mode_t
func F__ZNK20Field_datetime_hires8get_TIMEEP13st_mysql_timePKh11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj
func F__ZN13Field_longstr27well_formed_copy_with_checkEPcmPK15charset_info_stPKcmmbPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj
func F__ZNK13Field_longstr10uncompressEP6StringS1_PKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Field_blob10get_lengthEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Field_blob10get_lengthEPKhj
func F__ZNK10Field_blob10get_lengthEPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Field_set5storeExb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Field_set5storeExb
func F__ZN9Field_set5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZNK17Column_definition12check_lengthEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Column_definition12check_lengthEjj
func F__ZNK17Column_definition12check_lengthEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Column_definition18fix_attributes_intEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Column_definition18fix_attributes_intEj
func F__ZN17Column_definition18fix_attributes_intEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition19fix_attributes_realEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Column_definition19fix_attributes_realEj
func F__ZN17Column_definition19fix_attributes_realEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definitionC2EP3THDP5FieldS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definitionC2EP3THDP5FieldS3_
func F__ZN17Column_definitionC2EP3THDP5FieldS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5Field26register_field_in_read_mapEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5Field26register_field_in_read_mapEv
func F__ZN5Field26register_field_in_read_mapEv(m *base.Module, l0 int32)

//go:linkname F__ZN5Field22val_lex_string_strmakeEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5Field22val_lex_string_strmakeEP11st_mem_root
func F__ZN5Field22val_lex_string_strmakeEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5Field17save_in_field_strEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5Field17save_in_field_strEPS_
func F__ZN5Field17save_in_field_strEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Field23get_identical_copy_funcEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK5Field23get_identical_copy_funcEv
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32

//go:linkname F_adler32 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_adler32
func F_adler32(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_inflate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_inflate
func F_inflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_inflateEnd
func F_inflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy
func F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb
func F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL10my_b_writeP11st_io_cachePKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10my_b_writeP11st_io_cachePKhm
func F__ZL10my_b_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9SORT_INFO15free_addon_buffEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9SORT_INFO15free_addon_buffEv
func F__ZN9SORT_INFO15free_addon_buffEv(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_partition4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition4infoEj
func F__ZN12ha_partition4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition21check_parallel_searchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ha_partition21check_parallel_searchEv
func F__ZN12ha_partition21check_parallel_searchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition15handle_pre_scanEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition15handle_pre_scanEbb
func F__ZN12ha_partition15handle_pre_scanEbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition17common_index_readEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition17common_index_readEPhb
func F__ZN12ha_partition17common_index_readEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition17common_first_lastEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition17common_first_lastEPh
func F__ZN12ha_partition17common_first_lastEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition23direct_update_rows_initEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition23direct_update_rows_initEP4ListI4ItemE
func F__ZN12ha_partition23direct_update_rows_initEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb
func F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type
func F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28ha_commit_checkpoint_requestPvPFvS_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28ha_commit_checkpoint_requestPvPFvS_E
func F__Z28ha_commit_checkpoint_requestPvPFvS_E(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26ha_disable_internal_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26ha_disable_internal_writesb
func F__Z26ha_disable_internal_writesb(m *base.Module, l0 int32)

//go:linkname F__Z17ha_rollback_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ha_rollback_transP3THDb
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_commit_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15ha_commit_transP3THDb
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b
func F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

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

//go:linkname F__ZN7handler27ha_was_semi_consistent_readEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler27ha_was_semi_consistent_readEv
func F__ZN7handler27ha_was_semi_consistent_readEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler21update_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler21update_auto_incrementEv
func F__ZN7handler21update_auto_incrementEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keym github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18print_keydup_errorP5TABLEP6st_keym
func F__Z18print_keydup_errorP5TABLEP6st_keym(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN6String6appendERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6String6appendERKS_
func F__ZN6String6appendERKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7handler18ha_bulk_update_rowEPKhS1_Py github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18ha_bulk_update_rowEPKhS1_Py
func F__ZN7handler18ha_bulk_update_rowEPKhS1_Py(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler11ha_truncateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler11ha_truncateEv
func F__ZN7handler11ha_truncateEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler8ha_resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_resetEv
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler17ha_check_overlapsEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler17ha_check_overlapsEPKhS1_
func F__ZN7handler17ha_check_overlapsEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler21ha_check_long_uniquesEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler21ha_check_long_uniquesEPKhS1_
func F__ZN7handler21ha_check_long_uniquesEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_dynamic_column_update_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_dynamic_column_update_copy
func F_dynamic_column_update_copy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_dynamic_column_time_store github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynamic_column_time_store
func F_dynamic_column_time_store(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12cmp_row_typeP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL12cmp_row_typeP4ItemS0_
func F__ZL12cmp_row_typeP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item
func F__ZL20convert_const_to_intP3THDP10Item_fieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string
func F__ZNK9Item_func29print_sql_mode_qualified_nameEP6String15enum_query_typeRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj
func F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21Regexp_processor_pcre7cleanupEv
func F__ZN21Regexp_processor_pcre7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre4execEPKcmm
func F__ZN21Regexp_processor_pcre4execEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_equal8containsEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_equal8containsEP5Field
func F__ZN10Item_equal8containsEP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b
func F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z9cmp_itemsP4ItemS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9cmp_itemsP4ItemS0_
func F__Z9cmp_itemsP4ItemS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item7val_strEP6StringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item7val_strEP6StringS1_PK15charset_info_st
func F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item20val_decimal_from_intEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4Item20val_decimal_from_intEP10my_decimal
func F__ZN4Item20val_decimal_from_intEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item23val_decimal_from_stringEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item23val_decimal_from_stringEP10my_decimal
func F__ZN4Item23val_decimal_from_stringEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4Item17print_item_w_nameEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4Item17print_item_w_nameEP6String15enum_query_type
func F__ZN4Item17print_item_w_nameEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4Item14set_expr_cacheEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item14set_expr_cacheEP3THD
func F__ZN4Item14set_expr_cacheEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_timeERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item17check_type_scalarERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item17check_type_scalarERK25st_mysql_const_lex_string
func F__ZNK4Item17check_type_scalarERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb
func F__ZN22Item_func_conv_charsetC2EP3THDP4ItemPK15charset_info_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t
func F__ZN11Item_stringC2EP3THDPK6StringPK15charset_info_stPj10Derivation17enum_repertoire_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4Item19locale_from_val_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item19locale_from_val_strEv
func F__ZN4Item19locale_from_val_strEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item25save_in_field_no_warningsEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item25save_in_field_no_warningsEP5Fieldb
func F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j
func F__ZN4Item15split_sum_func2EP3THD20Bounds_checked_arrayIPS_ER4ListIS_EPS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK16Item_func_or_sum9deep_copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK16Item_func_or_sum9deep_copyEP3THD
func F__ZNK16Item_func_or_sum9deep_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Item_field9set_fieldEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field9set_fieldEP5Field
func F__ZN10Item_field9set_fieldEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12Item_decimalC2EP3THDxb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_decimalC2EP3THDxb
func F__ZN12Item_decimalC2EP3THDxb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej
func F__ZN10Item_param8set_timeEP13st_mysql_time25enum_mysql_timestamp_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10Item_param9set_valueEP3THDP11sp_rcontextPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_param9set_valueEP3THDP11sp_rcontextPP4Item
func F__ZN10Item_param9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root
func F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm
func F__ZN17Item_hex_constant15hex_string_initEP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string10append_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string10append_hexEPKcj
func F__ZN13Binary_string10append_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet
func F__ZN21Item_datetime_literalC2EP3THDPK8Datetimet(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex
func F__ZL25get_field_item_for_havingP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_ref10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Item_ref10fix_fieldsEP3THDPP4Item
func F__ZN8Item_ref10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex
func F__ZN9Item_args27excl_dep_on_grouping_fieldsEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18resolve_const_itemP3THDPP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18resolve_const_itemP3THDPP4ItemS2_
func F__Z18resolve_const_itemP3THDPP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler
func F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Item_cache_temporal12store_packedExP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporal12store_packedExP4Item
func F__ZN19Item_cache_temporal12store_packedExP4Item(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F_my_crc32c github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_crc32c
func F_my_crc32c(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E
func F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args15alloc_argumentsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Item_args15alloc_argumentsEP3THDj
func F__ZN9Item_args15alloc_argumentsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func36check_argument_types_can_return_textEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func36check_argument_types_can_return_textEjj
func F__ZNK9Item_func36check_argument_types_can_return_textEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE
func F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv
func F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func14split_sum_funcEP3THD20Bounds_checked_arrayIP4ItemER4ListIS3_Ej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_func14split_sum_funcEP3THD20Bounds_checked_arrayIP4ItemER4ListIS3_Ej
func F__ZN9Item_func14split_sum_funcEP3THD20Bounds_checked_arrayIP4ItemER4ListIS3_Ej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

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

//go:linkname F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldbb
func F__ZN22Item_func_set_user_var13save_in_fieldEP5Fieldbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler
func F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE
func F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6String6appendEPKcjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6String6appendEPKcjj
func F__ZN6String6appendEPKcjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_
func F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relD2Ev
func F__ZN29Item_func_spatial_precise_relD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE
func F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

//go:linkname F__ZNSt3__215__throw_failureB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__throw_failureB8ne200100EPKc
func F__ZNSt3__215__throw_failureB8ne200100EPKc(m *base.Module)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base4swapERS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base4swapERS0_
func F__ZNSt3__28ios_base4swapERS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv
func F__ZNSt3__28ios_base33__set_badbit_and_consider_rethrowEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_casemap github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_casemap
func F_casemap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc
func F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100IjEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100IyEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z
func F__ZNSt3__217__libcpp_sscanf_lEPKcP15__locale_structS1_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_
func F__ZNKSt3__29__num_getIwE12__do_widen_pIwEEPKT_RNS_8ios_baseEPS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw
func F__ZNSt3__29__num_getIwE17__stage2_int_prepERNS_8ios_baseERw(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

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

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IlEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE23__do_put_floating_pointB8ne200100IeEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev
func F__ZNSt3__27codecvtIwc11__mbstate_tED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIwLb1EE4initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__217moneypunct_bynameIwLb1EE4initEPKc
func F__ZNSt3__217moneypunct_bynameIwLb1EE4initEPKc(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F_uncompress github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_uncompress
func F_uncompress(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def
func F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb
func F__ZN23Item_func_dyncol_create17prepare_argumentsEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v1212report_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v1212report_errorEPKc
func F__ZN3fmt3v1212report_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc
func F__ZN3fmt3v1212format_errorCI2St13runtime_errorEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE
func F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE
func F__ZN3fmt3v126detail4fillIcNS0_14basic_appenderIcEEEET0_S5_mRKNS0_11basic_specsE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_
func F__ZZN3fmt3v126detail9write_intIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsEENKUlS4_E_clES4_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_
func F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_(m *base.Module, l0 int32, l1 float32)

//go:linkname F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_
func F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_
func F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi
func F__ZN3fmt3v126detail13format_dragonENS1_8basic_fpIoEEjiRNS1_6bufferIcEERi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sum7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum7cleanupEv
func F__ZN8Item_sum7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN12Item_sum_str10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Item_sum_str10fix_fieldsEP3THDPP4Item
func F__ZN12Item_sum_str10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_group_concatC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Item_func_group_concatC2EP3THDPS_
func F__ZN22Item_func_group_concatC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_func_group_concat7val_strEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN22Item_func_group_concat7val_strEP6String
func F__ZN22Item_func_group_concat7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Item_func_date_format13format_lengthEPK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Item_func_date_format13format_lengthEPK6String
func F__ZN21Item_func_date_format13format_lengthEPK6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String9append_wcEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9append_wcEm
func F__ZN6String9append_wcEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Item_char_typecast26fix_length_and_dec_genericEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Item_char_typecast26fix_length_and_dec_genericEv
func F__ZN18Item_char_typecast26fix_length_and_dec_genericEv(m *base.Module, l0 int32)

//go:linkname F__ZN18Item_timestampfunc11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Item_timestampfunc11to_datetimeEP3THD
func F__ZN18Item_timestampfunc11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN16Item_func_tocharD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Item_func_tocharD2Ev
func F__ZN16Item_func_tocharD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_
func F__ZN16Parser_templates4OR4CI6ParserNS_13OR_CONTAINER3IS1_NS1_17Unsigned_currencyENS1_15Prefix_currencyENS1_21Currency_prefix_flagsENS1_11ApproximateEEENS_4AND2IS1_NS_11TokenParserIS1_LN9Tokenizer7TokenIDE263EEENS_3OPTIS1_NS_4OR2CIS1_NS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS8_IS1_NSE_IS1_NSF_IS1_SH_NS1_7IntegerENS1_8FractionEEENS8_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsESK_EENS1_15Integer_elementELSB_0ELm1EEENSD_IS1_NSE_IS1_NS2_IS1_SL_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENSL_34pDVCLU_signature_Opt_Fraction_bodyENSL_24pDV_Opt_Postfix_currencyEEEEEEESZ_EENSD_IS1_NS9_IS1_LSB_265EEEEEEES14_EEEEEENS8_IS1_NSN_IS1_NSO_IS1_NS1_12LS_containerES5_EENS_11TokenChoiceIS1_NS_16TokenChoiceCond2IS1_LSB_66ELSB_36EEEEELSB_0ELm1EEENSD_IS1_NSE_IS1_NSO_IS1_SG_S6_EENS8_IS1_NS1_14Zeros_or_ninesES17_EESZ_EEEEEENS8_IS1_NS1B_IS1_NS4_4CondEEENSD_IS1_NSE_IS1_NSF_IS1_NS1_20LFlagged_approximateES5_S6_EENSE_IS1_S1G_NS8_IS1_S1H_NSD_IS1_NSE_IS1_SJ_NS8_IS1_NSE_IS1_SM_NS8_IS1_SS_NSD_IS1_NS8_IS1_NS1_22Fraction_pDV_signatureENSN_IS1_NSO_IS1_SP_SU_EENS1_18Fractional_elementELSB_0ELm0EEEEEEEEENSL_3pDVEEES14_EES14_EEEEEES1X_EENS8_IS1_NS9_IS1_LSB_66EEENSD_IS1_S23_EEEEEEEEEENS_4AND3IS1_S1X_S14_NSD_IS1_NS1B_IS1_NSV_4CondEEEEEEEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_
func F__ZN16Parser_templates4OR2CI6ParserNS_13OR_CONTAINER2IS1_NS1_16Approximate_tailENS1_12Decimal_tailENS1_4EEEEEEENS_4AND2IS1_NS0_IS1_NS2_IS1_S4_NS1_7IntegerENS1_8FractionEEENS7_IS1_NS_4LISTIS1_NS_10CONTAINER1IS1_NS1_6DigitsES8_EENS1_15Integer_elementELN9Tokenizer7TokenIDE0ELm1EEENS_3OPTIS1_NS0_IS1_NS_13OR_CONTAINER3IS1_S9_NS1_20Dec_delimiter_pDVCLUENS1_13Fraction_bodyENS1_16Postfix_currencyEEENS9_34pDVCLU_signature_Opt_Fraction_bodyENS9_24pDV_Opt_Postfix_currencyEEEEEEESR_EENSJ_IS1_NS_11TokenParserIS1_LSH_265EEEEEEESX_EC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL7eq_funcP3THDiP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL7eq_funcP3THDiP4ItemS2_
func F__ZL7eq_funcP3THDiP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24my_xpath_parse_UnaryExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL24my_xpath_parse_UnaryExprP11my_xpath_st
func F__ZL24my_xpath_parse_UnaryExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F_json_normalize github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_normalize
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_
func F__Z23json_path_parts_comparePK25st_mem_root_dynamic_arrayPK19st_json_path_step_tS4_S1_S4_S4_16json_value_typesPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_path_error_exPKcP14st_json_path_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi
func F__ZL9json_niceP16st_json_engine_tP6StringN21Item_func_json_format7formatsEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN23Item_func_json_containsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN23Item_func_json_containsD2Ev
func F__ZN23Item_func_json_containsD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array
func F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z11key_restorePhPKhP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11key_restorePhPKhP6st_keyj
func F__Z11key_restorePhPKhP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z7key_cmpP16st_key_part_infoPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7key_cmpP16st_key_part_infoPKhj
func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN17binlog_cache_data23reset_for_engine_binlogEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17binlog_cache_data23reset_for_engine_binlogEv
func F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m *base.Module, l0 int32)

//go:linkname F__ZN17binlog_cache_data5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17binlog_cache_data5resetEv
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD
func F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD26get_binlog_flags_for_alterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD26get_binlog_flags_for_alterEv
func F__ZN3THD26get_binlog_flags_for_alterEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD29get_binlog_start_alter_seq_noEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD29get_binlog_start_alter_seq_noEv
func F__ZN3THD29get_binlog_start_alter_seq_noEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN3THD23binlog_write_table_mapsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD23binlog_write_table_mapsEv
func F__ZN3THD23binlog_write_table_mapsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory
func F__ZN9Event_log26prepare_pending_rows_eventEP3THDP5TABLEP17binlog_cache_datajmb18Rows_event_factory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z17general_log_writeP3THD19enum_server_commandPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17general_log_writeP3THD19enum_server_commandPKcm
func F__Z17general_log_writeP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN17binlog_cache_data24init_file_reserved_bytesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17binlog_cache_data24init_file_reserved_bytesEv
func F__ZN17binlog_cache_data24init_file_reserved_bytesEv(m *base.Module, l0 int32) int32

//go:linkname F_compressBound github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_compressBound
func F_compressBound(m *base.Module, l0 int32) int32

//go:linkname F__ZN28Format_description_log_event20master_version_splitC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN28Format_description_log_event20master_version_splitC2EPKc
func F__ZN28Format_description_log_event20master_version_splitC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Log_event26read_log_event_no_checksumEPKhmPPKcPK28Format_description_log_event github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Log_event26read_log_event_no_checksumEPKhmPPKcPK28Format_description_log_event
func F__ZN9Log_event26read_log_event_no_checksumEPKhmPPKcPK28Format_description_log_event(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Rows_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Rows_log_eventD2Ev
func F__ZN14Rows_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z19append_query_stringPK15charset_info_stP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19append_query_stringPK15charset_info_stP6StringPKcmb
func F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type
func F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal9to_binaryEPhitj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10my_decimal9to_binaryEPhitj
func F__ZNK10my_decimal9to_binaryEPhitj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_
func F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18my_decimal2secondsPK10my_decimalPyPmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18my_decimal2secondsPK10my_decimalPyPmS3_
func F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb
func F__ZN7SEL_ARG13store_min_keyEP8KEY_PARTPPhPjjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG
func F__ZL28enforce_sel_arg_weight_limitP15RANGE_OPT_PARAMjP7SEL_ARG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_
func F__ZL6key_orP15RANGE_OPT_PARAMP7SEL_ARGS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10SQL_SELECT7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT7cleanupEv
func F__ZN10SQL_SELECT7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN10SQL_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECTD2Ev
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN18Json_writer_object3addEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18Json_writer_object3addEPKcS1_
func F__ZN18Json_writer_object3addEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string
func F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info
func F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN17Json_writer_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Json_writer_arrayD2Ev
func F__ZN17Json_writer_arrayD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_objectC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_objectC2EP3THDPKc
func F__ZN18Json_writer_objectC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Json_writer_object3addEPKcd
func F__ZN18Json_writer_object3addEPKcd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN18Json_writer_object3addIjvEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object3addIjvEERS_PKcT_
func F__ZN18Json_writer_object3addIjvEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb
func F__ZL20get_key_scans_paramsP5PARAMP8SEL_TREEbbdyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int64, l6 int32) int32

//go:linkname F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb
func F__ZL22get_best_ror_intersectPK5PARAMP8SEL_TREEdPbb(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32

//go:linkname F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM
func F__ZN4Item21get_mm_tree_for_constEP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item
func F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item
func F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z13get_ft_selectP3THDP5TABLEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13get_ft_selectP3THDP5TABLEj
func F__Z13get_ft_selectP3THDP5TABLEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24get_quick_select_for_refP3THDP5TABLEP12st_table_refy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24get_quick_select_for_refP3THDP5TABLEP12st_table_refy
func F__Z24get_quick_select_for_refP3THDP5TABLEP12st_table_refy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN26QUICK_GROUP_MIN_MAX_SELECT15cmp_min_max_keyEPKht github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN26QUICK_GROUP_MIN_MAX_SELECT15cmp_min_max_keyEPKht
func F__ZN26QUICK_GROUP_MIN_MAX_SELECT15cmp_min_max_keyEPKht(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL16is_upper_key_colP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL16is_upper_key_colP4Item
func F__ZL16is_upper_key_colP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_
func F__ZL27trace_upper_removal_rewriteP3THDP4ItemS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11simple_predP9Item_funcPP4ItemPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11simple_predP9Item_funcPP4ItemPb
func F__Z11simple_predP9Item_funcPP4ItemPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option
func F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_
func F__Z21rename_in_schema_fileP3THDPKcS2_S2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb
func F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook
func F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Protocol19wire_net_store_dataEPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Protocol19wire_net_store_dataEPKhm
func F__ZN8Protocol19wire_net_store_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15rr_handle_errorP11READ_RECORDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15rr_handle_errorP11READ_RECORDi
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__Z20throw_bounds_warningP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20throw_bounds_warningP3THDPKcS2_
func F__Z20throw_bounds_warningP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcbbx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20throw_bounds_warningP3THDPKcbbx
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String
func F__ZN9Gis_point14init_from_jsonEP16st_json_engine_tbP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17append_json_pointP6StringjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17append_json_pointP6StringjPKc
func F__ZL17append_json_pointP6StringjPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64)

//go:linkname F__Z22sp_cache_enforce_limitP8sp_cachem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22sp_cache_enforce_limitP8sp_cachem
func F__Z22sp_cache_enforce_limitP8sp_cachem(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST
func F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name
func F__ZNK10Sp_handler16add_used_routineEP17Query_tables_listP11Query_arenaPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST
func F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12Item_splocal14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_splocal14append_for_logEP3THDP6String
func F__ZN12Item_splocal14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22Item_splocal_row_field14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN22Item_splocal_row_field14append_for_logEP3THDP6String
func F__ZN22Item_splocal_row_field14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type
func F__ZN10sp_package7LexList14find_qualifiedERK25st_mysql_const_lex_string12enum_sp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head12set_stmt_endEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head12set_stmt_endEP3THDPKc
func F__ZN7sp_head12set_stmt_endEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head21check_unresolved_gotoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_head21check_unresolved_gotoEv
func F__ZN7sp_head21check_unresolved_gotoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label
func F__ZN7sp_head37add_instr_jump_forward_with_backpatchEP3THDP11sp_pcontextP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE
func F__ZN7sp_head13add_mark_leadEjP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_
func F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv
func F__ZNK7sp_head41check_group_aggregate_instructions_forbidEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE
func F__ZN11sp_pcontext12push_contextEP3THDP7sp_headNS_10enum_scopeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E
func F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext10find_labelEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb
func F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9sp_cursor5closeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9sp_cursor5closeEP3THD
func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11sp_rcontext11pop_cursorsEP3THDm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11sp_rcontext11pop_cursorsEP3THDm
func F__ZN11sp_rcontext11pop_cursorsEP3THDm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm
func F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9sp_cursor7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9sp_cursor7destroyEv
func F__ZN9sp_cursor7destroyEv(m *base.Module, l0 int32)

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

//go:linkname F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_
func F__Z15drop_open_tableP3THDP5TABLEPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket
func F__ZN18Locked_tables_list19unlock_locked_tableEP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11lock_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11lock_tablesP3THDP10TABLE_LISTjj
func F__Z11lock_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy
func F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb
func F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_
func F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z10wrap_identP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10wrap_identP3THDPP4Item
func F__Z10wrap_identP3THDPP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13setup_on_exprP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13setup_on_exprP3THDP10TABLE_LISTb
func F__Z13setup_on_exprP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb
func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z12init_ftfuncsP3THDP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12init_ftfuncsP3THDP13st_select_lexb
func F__Z12init_ftfuncsP3THDP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28dynamic_column_error_message23enum_dyncol_func_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dynamic_column_error_message23enum_dyncol_func_result
func F__Z28dynamic_column_error_message23enum_dyncol_func_result(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE23hlindexes_on_delete_allEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE23hlindexes_on_delete_allEb
func F__ZN5TABLE23hlindexes_on_delete_allEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Querycache_stream8load_strEP11st_mem_rootPj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Querycache_stream8load_strEP11st_mem_rootPj
func F__ZN17Querycache_stream8load_strEP11st_mem_rootPj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache4lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache4lockEP3THD
func F__ZN11Query_cache4lockEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache6unlockEv
func F__ZN11Query_cache6unlockEv(m *base.Module)

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache5abortEP3THDP15Query_cache_tls github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Query_cache5abortEP3THDP15Query_cache_tls
func F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_cache5flushEv
func F__ZN11Query_cache5flushEv(m *base.Module)

//go:linkname F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc
func F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_subselect5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Item_subselect5printEP6String15enum_query_type
func F__ZN14Item_subselect5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN14Item_subselectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Item_subselectD2Ev
func F__ZN14Item_subselectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_in_subselect43disable_cond_guard_for_const_null_left_exprEi github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_in_subselect43disable_cond_guard_for_const_null_left_exprEi
func F__ZN17Item_in_subselect43disable_cond_guard_for_const_null_left_exprEi(m *base.Module, l0 int32)

//go:linkname F__ZN18Json_writer_object17add_select_numberEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object17add_select_numberEj
func F__ZN18Json_writer_object17add_select_numberEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh
func F__Z8pack_rowP5TABLEPK9st_bitmapPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD15raise_conditionEPK13Sql_condition github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD15raise_conditionEPK13Sql_condition
func F__ZN3THD15raise_conditionEPK13Sql_condition(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11Query_arena15set_query_arenaEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_arena15set_query_arenaEPS_
func F__ZN11Query_arena15set_query_arenaEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_
func F__ZN3THD25set_n_backup_active_arenaEP11Query_arenaS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Statement_map6insertEP3THDP9Statement github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Statement_map6insertEP3THDP9Statement
func F__ZN13Statement_map6insertEP3THDP9Statement(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Statement_map5eraseEP9Statement github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Statement_map5eraseEP9Statement
func F__ZN13Statement_map5eraseEP9Statement(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK16Security_context17priv_user_matchesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Security_context17priv_user_matchesEPKS_
func F__ZNK16Security_context17priv_user_matchesEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_
func F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_progress_report github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_progress_report
func F_thd_progress_report(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev
func F__ZN12_GLOBAL__N_115Row_data_memoryD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image
func F__Z25binlog_prepare_row_imagesP5TABLE21enum_binlog_row_image(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD31binlog_flush_pending_rows_eventEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD31binlog_flush_pending_rows_eventEbb
func F__ZN3THD31binlog_flush_pending_rows_eventEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL9put_dboptPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL9put_dboptPKcP23Schema_specification_st
func F__ZL9put_dboptPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb
func F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12multi_delete19rowid_table_deletesEP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12multi_delete19rowid_table_deletesEP5TABLEb
func F__ZN12multi_delete19rowid_table_deletesEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST
func F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj
func F__Z27mysql_handle_single_derivedP3LEXP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Sql_condition24set_builtin_message_textEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Sql_condition24set_builtin_message_textEPKc
func F__ZN13Sql_condition24set_builtin_message_textEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Diagnostics_areaC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Diagnostics_areaC2Eybb
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN12Warning_infoC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_infoC2Eybb
func F__ZN12Warning_infoC2Eybb(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN12Warning_infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Warning_infoD2Ev
func F__ZN12Warning_infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN12Warning_info19append_warning_infoEP3THDPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info19append_warning_infoEP3THDPKS_
func F__ZN12Warning_info19append_warning_infoEP3THDPKS_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24convert_error_to_warningP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24convert_error_to_warningP3THD
func F__Z24convert_error_to_warningP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN13select_insert16abort_result_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13select_insert16abort_result_setEv
func F__ZN13select_insert16abort_result_setEv(m *base.Module, l0 int32)

//go:linkname F__Z17dd_recreate_tableP3THDPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17dd_recreate_tableP3THDPKcS2_
func F__Z17dd_recreate_tableP3THDPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item
func F__ZN3LEX19set_system_variableE13enum_var_typeP7sys_varPK16Lex_ident_sys_stP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX16main_select_pushEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX16main_select_pushEb
func F__ZN3LEX16main_select_pushEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEXC2Ev
func F__ZN3LEXC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX5startEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX5startEP3THD
func F__ZN3LEX5startEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_
func F__ZN3LEX17new_sp_instr_stmtEP3THDRK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18st_select_lex_unit14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit14set_nest_levelEi
func F__ZN18st_select_lex_unit14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex16check_parametersEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex16check_parametersEPS_
func F__ZN13st_select_lex16check_parametersEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__Z7lex_endP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z7lex_endP3LEX
func F__Z7lex_endP3LEX(m *base.Module, l0 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_wc_mb_utf8mb3_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_wc_mb_utf8mb3_escape
func F_my_wc_mb_utf8mb3_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD
func F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX25restore_set_statement_varEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25restore_set_statement_varEv
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX48sp_variable_declarations_cursor_rowtype_finalizeEP3THDijP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_
func F__ZN3LEX47sp_variable_declarations_table_rowtype_finalizeEP3THDiRK25st_mysql_const_lex_stringS4_P4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label
func F__ZN3LEX17sp_block_finalizeEP3THD14Lex_spblock_stPP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX21stmt_prepare_validateEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX21stmt_prepare_validateEPKc
func F__ZN3LEX21stmt_prepare_validateEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb
func F__ZN3LEX17sp_change_contextEP3THDPK11sp_pcontextb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX16sp_continue_loopEP3THDP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX16sp_continue_loopEP3THDP8sp_label
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item
func F__ZN3LEX28mark_item_ident_for_ora_joinEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_
func F__ZN3LEX17create_item_identEP3THDPK16Lex_ident_cli_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st
func F__ZN16Lex_ident_sys_st14copy_ident_cliEPK3THDPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_
func F__ZN16Parser_templates4AND2I21Optimizer_hint_parserNS1_10Table_nameENS1_11Opt_qb_nameEEC2EPS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_
func F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17setup_oracle_joinP3THDPP4ItemP10TABLE_LISTR10SQL_I_ListIS4_EP4ListIS4_EPS9_IS1_E github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17setup_oracle_joinP3THDPP4ItemP10TABLE_LISTR10SQL_I_ListIS4_EP4ListIS4_EPS9_IS1_E
func F__Z17setup_oracle_joinP3THDPP4ItemP10TABLE_LISTR10SQL_I_ListIS4_EP4ListIS4_EPS9_IS1_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc
func F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15is_update_query16enum_sql_command github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15is_update_query16enum_sql_command
func F__Z15is_update_query16enum_sql_command(m *base.Module, l0 int32) int32

//go:linkname F__Z11alloc_queryP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11alloc_queryP3THDPKcm
func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21mysql_execute_commandP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21mysql_execute_commandP3THDb
func F__Z21mysql_execute_commandP3THDb(m *base.Module, l0 int32) int32

//go:linkname F__Z13cleanup_itemsP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13cleanup_itemsP4Item
func F__Z13cleanup_itemsP4Item(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z18check_ident_lengthPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18check_ident_lengthPK25st_mysql_const_lex_string
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb
func F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19add_part_field_listP3THDP6String4ListIKcE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19add_part_field_listP3THDP6String4ListIKcE
func F__ZL19add_part_field_listP3THDP6String4ListIKcE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL22add_key_with_algorithmP6StringPK14partition_info github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22add_key_with_algorithmP6StringPK14partition_info
func F__ZL22add_key_with_algorithmP6StringPK14partition_info(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22add_column_list_valuesP6StringP14partition_infoP10p_elem_valP14HA_CREATE_INFOP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22add_column_list_valuesP6StringP14partition_infoP10p_elem_valP14HA_CREATE_INFOP10Alter_info
func F__ZL22add_column_list_valuesP6StringP14partition_infoP10p_elem_valP14HA_CREATE_INFOP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL23add_server_part_optionsP6StringP17partition_element github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL23add_server_part_optionsP6StringP17partition_element
func F__ZL23add_server_part_optionsP6StringP17partition_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26verify_data_with_partitionP5TABLES0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26verify_data_with_partitionP5TABLES0_j
func F__Z26verify_data_with_partitionP5TABLES0_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type
func F__Z30log_partition_alter_to_ddl_logP18st_lock_param_type(m *base.Module, l0 int32)

//go:linkname F__ZL23mysql_change_partitionsP18st_lock_param_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL23mysql_change_partitionsP18st_lock_param_typeb
func F__ZL23mysql_change_partitionsP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state
func F__ZL18write_log_drop_frmP18st_lock_param_typeP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum
func F__ZL26log_drop_or_convert_actionP18st_lock_param_typePjPKcS3_b15log_action_enum(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL21mysql_drop_partitionsP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL21mysql_drop_partitionsP18st_lock_param_type
func F__ZL21mysql_drop_partitionsP18st_lock_param_type(m *base.Module, l0 int32) int32

//go:linkname F__ZL19write_log_completedP16st_ddl_log_stateb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL19write_log_completedP16st_ddl_log_stateb
func F__ZL19write_log_completedP16st_ddl_log_stateb(m *base.Module, l0 int32)

//go:linkname F__ZL29alter_partition_lock_handlingP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL29alter_partition_lock_handlingP18st_lock_param_type
func F__ZL29alter_partition_lock_handlingP18st_lock_param_type(m *base.Module, l0 int32) int32

//go:linkname F__ZL27write_log_convert_partitionP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27write_log_convert_partitionP18st_lock_param_type
func F__ZL27write_log_convert_partitionP18st_lock_param_type(m *base.Module, l0 int32) int32

//go:linkname F__ZL17alter_close_tableP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17alter_close_tableP18st_lock_param_type
func F__ZL17alter_close_tableP18st_lock_param_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb
func F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL30write_log_add_change_partitionP18st_lock_param_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL30write_log_add_change_partitionP18st_lock_param_type
func F__ZL30write_log_add_change_partitionP18st_lock_param_type(m *base.Module, l0 int32) int32

//go:linkname F__Z21create_partition_namePcmPKcS1_jb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_partition_namePcmPKcS1_jb
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi
func F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17cleanup_variablesP16system_variables github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL17cleanup_variablesP16system_variables
func F__ZL17cleanup_variablesP16system_variables(m *base.Module, l0 int32)

//go:linkname F__Z30sync_dynamic_session_variablesP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z30sync_dynamic_session_variablesP3THDb
func F__Z30sync_dynamic_session_variablesP3THDb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Prepared_statementC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Prepared_statementC2EP3THD
func F__ZN18Prepared_statementC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Prepared_statement7prepareEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Prepared_statement7prepareEPKcj
func F__ZN18Prepared_statement7prepareEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String
func F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Prepared_statementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statementD2Ev
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_join_table24build_range_rowid_filterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_join_table24build_range_rowid_filterEv
func F__ZN13st_join_table24build_range_rowid_filterEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL20evaluate_join_recordP4JOINP13st_join_tablei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20evaluate_join_recordP4JOINP13st_join_tablei
func F__ZL20evaluate_join_recordP4JOINP13st_join_tablei(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN10exec_innerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4JOIN10exec_innerEv
func F__ZN4JOIN10exec_innerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb
func F__ZL20period_get_conditionP3THDP10TABLE_LISTP13st_select_lexP19vers_select_conds_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb
func F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object14add_table_nameEPK13st_join_table
func F__ZN18Json_writer_object14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj
func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_
func F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32)

//go:linkname F__ZN10TABLE_LIST13is_active_sjmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_active_sjmEv
func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14open_tmp_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_tmp_tableP5TABLE
func F__Z14open_tmp_tableP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZL20test_if_quick_selectP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20test_if_quick_selectP13st_join_table
func F__ZL20test_if_quick_selectP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN13change_resultEP13select_resultS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4JOIN13change_resultEP13select_resultS1_
func F__ZN4JOIN13change_resultEP13select_resultS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy
func F__ZL35build_notnull_conds_for_range_scansP4JOINP4Itemy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb
func F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option
func F__Z21append_create_optionsP3THDP6StringP19engine_option_valuebP25st_ha_create_table_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_
func F__Z14append_definerP3THDP6StringPK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb
func F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST
func F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_
func F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item
func F__ZL17show_status_arrayP3THDPKcP17st_mysql_show_var13enum_var_typeP17system_status_varRK25st_mysql_const_lex_stringP5TABLEbP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state
func F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datetime4zeroEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Datetime4zeroEv
func F__ZN8Datetime4zeroEv(m *base.Module, l0 int32)

//go:linkname F__ZN19TABLE_STATISTICS_CBD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19TABLE_STATISTICS_CBD2Ev
func F__ZN19TABLE_STATISTICS_CBD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Binary_string10real_allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string10real_allocEm
func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string11realloc_rawEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string11realloc_rawEm
func F__ZN13Binary_string11realloc_rawEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String7set_intExbPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String7set_intExbPK15charset_info_st
func F__ZN6String7set_intExbPK15charset_info_st(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7set_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string7set_hexEPKcj
func F__ZN13Binary_string7set_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type
func F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj
func F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN13Binary_string4copyERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Binary_string4copyERKS_
func F__ZN13Binary_string4copyERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st
func F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13Binary_string4fillEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Binary_string4fillEmc
func F__ZN13Binary_string4fillEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string18realloc_with_extraEm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string18realloc_with_extraEm
func F__ZN13Binary_string18realloc_with_extraEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string15append_longlongEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string15append_longlongEx
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN13Binary_string16append_ulonglongEy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Binary_string16append_ulonglongEy
func F__ZN13Binary_string16append_ulonglongEy(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN13Binary_string6shrinkEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string6shrinkEm
func F__ZN13Binary_string6shrinkEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String15append_semi_hexEPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6String15append_semi_hexEPKcjPK15charset_info_st
func F__ZN6String15append_semi_hexEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21tablename_to_filenamePKcPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21tablename_to_filenamePKcPcm
func F__Z21tablename_to_filenamePKcPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc
func F__Z19make_tmp_table_nameP3THDP19st_mysql_lex_stringPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb
func F__Z27build_table_shadow_filenamePcmP18st_lock_param_typeb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15mysql_write_frmP18st_lock_param_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15mysql_write_frmP18st_lock_param_typej
func F__Z15mysql_write_frmP18st_lock_param_typej(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28write_bin_log_with_if_existsP3THDbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28write_bin_log_with_if_existsP3THDbbbb
func F__Z28write_bin_log_with_if_existsP3THDbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb
func F__Z14log_drop_tableP3THDPK25st_mysql_const_lex_stringS3_S3_bPK34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes
func F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb
func F__Z17mysql_alter_tableP3THDPK25st_mysql_const_lex_stringS3_P22Table_specification_stP10TABLE_LISTP13Recreate_infoP10Alter_infojP8st_orderbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16ddl_log_completeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ddl_log_completeP16st_ddl_log_state
func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32)

//go:linkname F__Z14ddl_log_revertP3THDP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ddl_log_revertP3THDP16st_ddl_log_state
func F__Z14ddl_log_revertP3THDP16st_ddl_log_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18ddl_log_update_xidP16st_ddl_log_statey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18ddl_log_update_xidP16st_ddl_log_statey
func F__Z18ddl_log_update_xidP16st_ddl_log_statey(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry
func F__ZL13ddl_log_writeP16st_ddl_log_stateP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb
func F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_
func F__ZN19Table_triggers_list17save_trigger_fileEP3THDPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type
func F__ZN19Table_triggers_list16mark_fields_usedE14trg_event_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit27reset_for_next_ps_executionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11select_unit27reset_for_next_ps_executionEv
func F__ZN11select_unit27reset_for_next_ps_executionEv(m *base.Module, l0 int32)

//go:linkname F__ZN18st_select_lex_unit18set_unique_excludeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18st_select_lex_unit18set_unique_excludeEv
func F__ZN18st_select_lex_unit18set_unique_excludeEv(m *base.Module, l0 int32)

//go:linkname F__ZN14Gcalc_function17reserve_op_bufferEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14Gcalc_function17reserve_op_bufferEj
func F__ZN14Gcalc_function17reserve_op_bufferEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN27Gcalc_operation_transporter10start_polyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN27Gcalc_operation_transporter10start_polyEv
func F__ZN27Gcalc_operation_transporter10start_polyEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj
func F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc
func F__Z17flagset_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN19Object_creation_ctx12set_n_backupEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Object_creation_ctx12set_n_backupEP3THD
func F__ZN19Object_creation_ctx12set_n_backupEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Object_creation_ctx11restore_envEP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19Object_creation_ctx11restore_envEP3THDPS_
func F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19Virtual_column_info8fix_exprEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19Virtual_column_info8fix_exprEP3THD
func F__ZN19Virtual_column_info8fix_exprEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE25check_sequence_privilegesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE25check_sequence_privilegesEP3THD
func F__ZN5TABLE25check_sequence_privilegesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE17vcol_cleanup_exprEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE17vcol_cleanup_exprEP3THD
func F__ZN5TABLE17vcol_cleanup_exprEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE
func F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z16append_unescapedP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16append_unescapedP6StringPKcmb
func F__Z16append_unescapedP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17check_column_nameRK11Lex_cstring github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17check_column_nameRK11Lex_cstring
func F__Z17check_column_nameRK11Lex_cstring(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def
func F__ZN18Table_check_intact5checkEP5TABLEPK18st_table_field_def(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb
func F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE
func F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb
func F__ZL21do_mark_index_columnsP5TABLEjP9st_bitmapb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5TABLE33mark_columns_per_binlog_row_imageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE33mark_columns_per_binlog_row_imageEv
func F__ZN5TABLE33mark_columns_per_binlog_row_imageEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE30mark_virtual_columns_for_writeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE30mark_virtual_columns_for_writeEb
func F__ZN5TABLE30mark_virtual_columns_for_writeEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17init_mdl_requestsP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17init_mdl_requestsP10TABLE_LIST
func F__Z17init_mdl_requestsP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST17reset_const_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST17reset_const_tableEv
func F__ZN10TABLE_LIST17reset_const_tableEv(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST21change_refs_to_fieldsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST21change_refs_to_fieldsEv
func F__ZN10TABLE_LIST21change_refs_to_fieldsEv(m *base.Module, l0 int32)

//go:linkname F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t
func F__ZN18Vers_history_point10check_unitEP3THDP19vers_select_conds_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string
func F__ZNK5TABLE18find_field_by_nameEPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t
func F__ZN8Temporal16make_from_doubleEP3THDPNS_4WarnEd11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32)

//go:linkname F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z16set_current_dateP3THDP13st_mysql_time github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16set_current_dateP3THDP13st_mysql_time
func F__Z16set_current_dateP3THDP13st_mysql_time(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10my_tz_findP3THDPK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z10my_tz_findP3THDPK6String
func F__Z10my_tz_findP3THDPK6String(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6Unique12get_use_costEP3THDPjmjmdbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6Unique12get_use_costEP3THDPjmjmdbPb
func F__ZN6Unique12get_use_costEP3THDPjmjmdbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) float64

//go:linkname F__ZN6UniqueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6UniqueD2Ev
func F__ZN6UniqueD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6Unique5flushEv
func F__ZN6Unique5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN6Unique5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6Unique5resetEv
func F__ZN6Unique5resetEv(m *base.Module, l0 int32)

//go:linkname F_XXH3_len_129to240_64b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_XXH3_len_129to240_64b
func F_XXH3_len_129to240_64b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F__ZN14partition_info19add_named_partitionEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info19add_named_partitionEPKcm
func F__ZN14partition_info19add_named_partitionEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj
func F__ZN14partition_info25set_up_default_partitionsEP3THDP7handlerP14HA_CREATE_INFOj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO
func F__ZN14partition_info28set_up_default_subpartitionsEP3THDP7handlerP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14partition_info13get_part_elemERK19Lex_ident_partitionPcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN14partition_info13get_part_elemERK19Lex_ident_partitionPcmPj
func F__ZN14partition_info13get_part_elemERK19Lex_ident_partitionPcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14partition_info16vers_check_limitEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info16vers_check_limitEP3THD
func F__ZN14partition_info16vers_check_limitEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23init_global_table_statsv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23init_global_table_statsv
func F__Z23init_global_table_statsv(m *base.Module)

//go:linkname F__ZN10Alter_infoC2ERKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Alter_infoC2ERKS_P11st_mem_root
func F__ZN10Alter_infoC2ERKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE
func F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28compare_table_with_partitionP3THDP5TABLES2_P17partition_elementj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28compare_table_with_partitionP3THDP5TABLES2_P17partition_elementj
func F__Z28compare_table_with_partitionP3THDP5TABLES2_P17partition_elementj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL26exchange_name_with_ddl_logP3THDPKcS2_S2_P10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26exchange_name_with_ddl_logP3THDPKcS2_S2_P10handlerton
func F__ZL26exchange_name_with_ddl_logP3THDPKcS2_S2_P10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition
func F__ZN21Sql_cmd_common_signal24eval_signal_informationsEP3THDP13Sql_condition(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st
func F__ZN29Sys_var_charset_collation_map14make_value_ptrEP3THDRK24Charset_collation_map_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb
func F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MHNSW_Share8get_nodeEPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11MHNSW_Share8get_nodeEPKv
func F__ZN11MHNSW_Share8get_nodeEPKv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11FVectorNode18alloc_neighborhoodEh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11FVectorNode18alloc_neighborhoodEh
func F__ZN11FVectorNode18alloc_neighborhoodEh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7FVector6createEPK11MHNSW_SharePvPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7FVector6createEPK11MHNSW_SharePvPKv
func F__ZN7FVector6createEPK11MHNSW_SharePvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11FVectorNode4saveEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11FVectorNode4saveEP5TABLE
func F__ZN11FVectorNode4saveEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb
func F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m *base.Module, l0 int32, l1 int32, l2 float32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m
func F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IyEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IPKvEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev
func F__ZNSt3__213basic_filebufIcNS_11char_traitsIcEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z20ut_sprintf_timestampPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20ut_sprintf_timestampPcm
func F__Z20ut_sprintf_timestampPcm(m *base.Module, l0 int32)

//go:linkname F__Z12ut_print_bufP8_IO_FILEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12ut_print_bufP8_IO_FILEPKvm
func F__Z12ut_print_bufP8_IO_FILEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm
func F__Z12ut_print_bufRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc
func F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9ut_strerr7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z9ut_strerr7dberr_t
func F__Z9ut_strerr7dberr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE
func F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsE7dberr_t
func F__ZN2ib6loggerlsE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib4infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN2ib4infoD2Ev
func F__ZN2ib4infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib4warnD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib4warnD2Ev
func F__ZN2ib4warnD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib5fatalD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib5fatalD2Ev
func F__ZN2ib5fatalD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN2ib14fatal_or_errorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib14fatal_or_errorD2Ev
func F__ZN2ib14fatal_or_errorD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_
func F__ZL13rbt_free_nodeP13ib_rbt_node_tS0_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE
func F__ZN5tpool10task_group14cancel_pendingEPNS_4taskE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5tpool10task_groupD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool10task_groupD2Ev
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool13waitable_task4waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5tpool13waitable_task4waitEv
func F__ZN5tpool13waitable_task4waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool13waitable_task7disableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5tpool13waitable_task7disableEv
func F__ZN5tpool13waitable_task7disableEv(m *base.Module)

//go:linkname F__ZN5tpool19thread_pool_genericD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5tpool19thread_pool_genericD2Ev
func F__ZN5tpool19thread_pool_genericD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z16ib_vector_createP10ib_alloc_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ib_vector_createP10ib_alloc_tmm
func F__Z16ib_vector_createP10ib_alloc_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16ib_vector_resizeP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16ib_vector_resizeP11ib_vector_t
func F__Z16ib_vector_resizeP11ib_vector_t(m *base.Module, l0 int32)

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

//go:linkname F__ZN9srw_lock_ILb1EE7rd_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9srw_lock_ILb1EE7rd_waitEv
func F__ZN9srw_lock_ILb1EE7rd_waitEv(m *base.Module, l0 int32)

//go:linkname F__ZN9srw_lock_ILb1EE7wr_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9srw_lock_ILb1EE7wr_waitEv
func F__ZN9srw_lock_ILb1EE7wr_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z19buf_calc_page_crc32PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19buf_calc_page_crc32PKh
func F__Z19buf_calc_page_crc32PKh(m *base.Module, l0 int32) int32

//go:linkname F__Z14ut_fold_binaryPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14ut_fold_binaryPKhm
func F__Z14ut_fold_binaryPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile5closeEv
func F__ZN8Datafile5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Datafile14open_or_createEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile14open_or_createEb
func F__ZN8Datafile14open_or_createEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention
func F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8Datafile21read_first_page_flagsEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Datafile21read_first_page_flagsEPKh
func F__ZN8Datafile21read_first_page_flagsEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile15read_first_pageEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile15read_first_pageEb
func F__ZN8Datafile15read_first_pageEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Datafile19validate_first_pageEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Datafile19validate_first_pageEPKh
func F__ZN8Datafile19validate_first_pageEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14read_link_filePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14read_link_filePKc
func F__ZL14read_link_filePKc(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Tablespace12delete_filesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Tablespace12delete_filesEv
func F__ZN10Tablespace12delete_filesEv(m *base.Module)

//go:linkname F__ZN13SysTablespace11parse_unitsEPcPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13SysTablespace11parse_unitsEPcPm
func F__ZN13SysTablespace11parse_unitsEPcPm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26vectorI8Datafile12ut_allocatorIS1_Lb1EEE24__emplace_back_slow_pathIJS1_EEEPS1_DpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26vectorI8Datafile12ut_allocatorIS1_Lb1EEE24__emplace_back_slow_pathIJS1_EEEPS1_DpOT_
func F__ZNSt3__26vectorI8Datafile12ut_allocatorIS1_Lb1EEE24__emplace_back_slow_pathIJS1_EEEPS1_DpOT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13SysTablespace8shutdownEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13SysTablespace8shutdownEv
func F__ZN13SysTablespace8shutdownEv(m *base.Module, l0 int32)

//go:linkname F__ZN13SysTablespace8set_sizeER8Datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13SysTablespace8set_sizeER8Datafile
func F__ZN13SysTablespace8set_sizeER8Datafile(m *base.Module, l0 int32) int32

//go:linkname F__ZN13SysTablespace11create_fileER8Datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13SysTablespace11create_fileER8Datafile
func F__ZN13SysTablespace11create_fileER8Datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13SysTablespace15check_file_specEPbm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13SysTablespace15check_file_specEPbm
func F__ZN13SysTablespace15check_file_specEPbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb
func F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z19sym_tab_add_int_litP9sym_tab_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19sym_tab_add_int_litP9sym_tab_tm
func F__Z19sym_tab_add_int_litP9sym_tab_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD
func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t
func F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t
func F__Z24buf_read_page_background9page_id_tP11fil_space_tP5trx_t(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t
func F__Z17trx_undo_add_pageP10trx_undo_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t
func F__ZL18trx_undo_free_pageP10trx_rseg_tbjjP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z15trx_undo_assignP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15trx_undo_assignP5mtr_tP7dberr_t
func F__Z15trx_undo_assignP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t
func F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t
func F__Z32srv_mon_process_existing_counter12monitor_id_t12mon_option_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t10drop_tableERK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t10drop_tableERK12dict_table_t
func F__ZN5trx_t10drop_tableERK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE
func F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy
func F__Z23row_mysql_handle_errorsP7dberr_tP5trx_tP9que_thr_tPKy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17row_prebuilt_freeP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17row_prebuilt_freeP14row_prebuilt_t
func F__Z17row_prebuilt_freeP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z14row_lock_tableP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14row_lock_tableP14row_prebuilt_t
func F__Z14row_lock_tableP14row_prebuilt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20row_unlock_for_mysqlP14row_prebuilt_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20row_unlock_for_mysqlP14row_prebuilt_tm
func F__Z20row_unlock_for_mysqlP14row_prebuilt_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t
func F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj
func F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t
func F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t
func F__Z19rtr_ins_enlarge_mbrP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t
func F__Z19rtr_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28rtr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tPK8dtuple_t15page_cur_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28rtr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tPK8dtuple_t15page_cur_mode_t
func F__Z28rtr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tPK8dtuple_t15page_cur_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZL20mem_heap_create_funcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20mem_heap_create_funcmm
func F__ZL20mem_heap_create_funcmm(m *base.Module, l0 int32) int32

//go:linkname F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t
func F__Z23ind_create_graph_createP12dict_index_tPKcP16mem_block_info_t16fil_encryption_tjPK16dict_add_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z22row_vers_impl_x_lockedP5trx_tPKhP12dict_index_tPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22row_vers_impl_x_lockedP5trx_tPKhP12dict_index_tPKt
func F__Z22row_vers_impl_x_lockedP5trx_tPKhP12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t
func F__Z34row_vers_build_for_consistent_readPKhP5mtr_tP12dict_index_tPPtP8ReadViewPP16mem_block_info_tSA_PPhPP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t
func F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_rollback_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22trx_rollback_for_mysqlP5trx_t
func F__Z22trx_rollback_for_mysqlP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t
func F__Z20fts_config_get_valueP5trx_tP11fts_table_tPKcP12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm
func F__Z20fts_config_get_ulintP5trx_tP11fts_table_tPKcPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL13fts_word_initP10fts_word_tPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL13fts_word_initP10fts_word_tPhm
func F__ZL13fts_word_initP10fts_word_tPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t
func F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_index_get_charsetP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21fts_index_get_charsetP12dict_index_t
func F__Z21fts_index_get_charsetP12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL14fts_drop_tableP5trx_tPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14fts_drop_tableP5trx_tPKcb
func F__ZL14fts_drop_tableP5trx_tPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb
func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fts_lock_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15fts_lock_tablesP5trx_tRK12dict_table_t
func F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm
func F__ZL27fts_create_in_mem_aux_tablePKcPK12dict_table_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19fts_get_next_doc_idPK12dict_table_tPy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19fts_get_next_doc_idPK12dict_table_tPy
func F__Z19fts_get_next_doc_idPK12dict_table_tPy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18fts_doc_ids_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18fts_doc_ids_createv
func F__Z18fts_doc_ids_createv(m *base.Module) int32

//go:linkname F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser
func F__ZL21fts_tokenize_documentP9fts_doc_tS0_P17st_mysql_ftparser(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t
func F__ZL17fts_cache_add_docP11fts_cache_tP17fts_index_cache_tyP8ib_rbt_t(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm
func F__ZL13fts_add_tokenP9fts_doc_t12fts_string_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL22fts_read_synced_doc_idPK12dict_table_tPyP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL22fts_read_synced_doc_idPK12dict_table_tPyP5trx_t
func F__ZL22fts_read_synced_doc_idPK12dict_table_tPyP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_
func F__Z23fts_doc_fetch_by_doc_idP13fts_get_doc_tyP12dict_index_tmPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24fts_valid_stopword_tablePKcPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z24fts_valid_stopword_tablePKcPS0_
func F__Z24fts_valid_stopword_tablePKcPS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14fts_sync_tableP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14fts_sync_tableP12dict_table_tb
func F__Z14fts_sync_tableP12dict_table_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18fts_get_token_sizePK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18fts_get_token_sizePK15charset_info_stPKcm
func F__Z18fts_get_token_sizePK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__26vectorIP8PageBulk12ut_allocatorIS2_Lb1EEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZN7BtrBulk7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7BtrBulk7releaseEv
func F__ZN7BtrBulk7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN7BtrBulk5latchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7BtrBulk5latchEv
func F__ZN7BtrBulk5latchEv(m *base.Module, l0 int32)

//go:linkname F__ZN7BtrBulk6finishE7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6finishE7dberr_t
func F__ZN7BtrBulk6finishE7dberr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_fts_psort_info_destroyP11fts_psort_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26row_fts_psort_info_destroyP11fts_psort_tS0_
func F__Z26row_fts_psort_info_destroyP11fts_psort_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19row_fts_start_psortP11fts_psort_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19row_fts_start_psortP11fts_psort_t
func F__Z19row_fts_start_psortP11fts_psort_t(m *base.Module, l0 int32)

//go:linkname F__Z28row_fts_start_parallel_mergeP11fts_psort_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z28row_fts_start_parallel_mergeP11fts_psort_t
func F__Z28row_fts_start_parallel_mergeP11fts_psort_t(m *base.Module, l0 int32)

//go:linkname F__Z20row_merge_buf_createP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20row_merge_buf_createP12dict_index_t
func F__Z20row_merge_buf_createP12dict_index_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t
func F__ZL24row_merge_buf_create_lowP15row_merge_buf_tP16mem_block_info_tP12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19row_merge_buf_emptyP15row_merge_buf_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19row_merge_buf_emptyP15row_merge_buf_t
func F__Z19row_merge_buf_emptyP15row_merge_buf_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm
func F__ZL20row_merge_tuple_sortPK12dict_index_tmmP15row_merge_dup_tP8mtuple_tS5_mm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t
func F__ZL19row_merge_tuple_cmpPK12dict_index_tmmRK8mtuple_tS4_P15row_merge_dup_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t
func F__Z19row_merge_buf_writePK15row_merge_buf_tPhP12merge_file_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t
func F__ZL18row_merge_buf_blobP8dfield_tP12merge_file_tPK12dict_index_tPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm
func F__Z15row_merge_writeRK13pfs_os_file_tmPKvPvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t
func F__Z14row_merge_sortP5trx_tPK15row_merge_dup_tP12merge_file_tPhP13pfs_os_file_tbddS6_mP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 float64, l8 int32) int32

//go:linkname F__ZL26row_merge_file_create_modePKci github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26row_merge_file_create_modePKci
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32

//go:linkname F__Z21row_merge_file_createP12merge_file_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21row_merge_file_createP12merge_file_tPKc
func F__Z21row_merge_file_createP12merge_file_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18spatial_index_info6insertEyP10btr_pcur_tRbP16mem_block_info_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18spatial_index_info6insertEyP10btr_pcur_tRbP16mem_block_info_tP5mtr_t
func F__ZN18spatial_index_info6insertEyP10btr_pcur_tRbP16mem_block_info_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t
func F__ZL30btr_pcur_move_to_next_user_recP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17row_merge_buf_addP15row_merge_buf_tP12dict_index_tPK12dict_table_tS5_P11fts_psort_tP8dtuple_tPK9row_ext_tPyP16mem_block_info_tP7dberr_tPSF_P5TABLEP5trx_tPKNSt3__23mapIjP10dict_col_tNSN_4lessIjEENSN_9allocatorINSN_4pairIKjSQ_EEEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17row_merge_buf_addP15row_merge_buf_tP12dict_index_tPK12dict_table_tS5_P11fts_psort_tP8dtuple_tPK9row_ext_tPyP16mem_block_info_tP7dberr_tPSF_P5TABLEP5trx_tPKNSt3__23mapIjP10dict_col_tNSN_4lessIjEENSN_9allocatorINSN_4pairIKjSQ_EEEEEE
func F__ZL17row_merge_buf_addP15row_merge_buf_tP12dict_index_tPK12dict_table_tS5_P11fts_psort_tP8dtuple_tPK9row_ext_tPyP16mem_block_info_tP7dberr_tPSF_P5TABLEP5trx_tPKNSt3__23mapIjP10dict_col_tNSN_4lessIjEENSN_9allocatorINSN_4pairIKjSQ_EEEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t
func F__ZL29row_merge_insert_index_tuplesP5trx_tP12dict_index_tPK12dict_table_tRK13pfs_os_file_tPhPK15row_merge_buf_tP7BtrBulkyddS9_mP16ut_stage_alter_tP12merge_file_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 float64, l9 float64, l10 int32, l11 int32) int32

//go:linkname F__ZN16row_merge_bulk_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16row_merge_bulk_tD2Ev
func F__ZN16row_merge_bulk_tD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN16row_merge_bulk_t17write_to_tmp_fileEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16row_merge_bulk_t17write_to_tmp_fileEm
func F__ZN16row_merge_bulk_t17write_to_tmp_fileEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22row_merge_bulk_buf_addP15row_merge_buf_tRK12dict_table_tRK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22row_merge_bulk_buf_addP15row_merge_buf_tRK12dict_table_tRK8dtuple_t
func F__ZL22row_merge_bulk_buf_addP15row_merge_buf_tRK12dict_table_tRK8dtuple_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t21bulk_insert_apply_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5trx_t21bulk_insert_apply_lowEv
func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t
func F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t
func F__Z25btr_cur_optimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tPK5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t
func F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32

//go:linkname F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t
func F__Z32btr_free_externally_stored_fieldP12dict_index_tPhPKhPKtP11buf_block_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t
func F__Z23btr_cur_node_ptr_deleteP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28btr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tP9btr_pos_tS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28btr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tP9btr_pos_tS4_
func F__Z28btr_estimate_n_rows_in_rangeP5trx_tP12dict_index_tP9btr_pos_tS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj
func F__ZL43btr_copy_externally_stored_field_prefix_lowPhjm9page_id_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t
func F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t
func F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt
func F__Z26row_build_row_ref_in_tupleP8dtuple_tPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t
func F__Z17row_get_clust_rec14btr_latch_modePKhP12dict_index_tPS3_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t
func F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm
func F__ZN10upd_node_t18vers_update_fieldsEPK5trx_tm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13pars_func_lowiPv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13pars_func_lowiPv
func F__ZL13pars_func_lowiPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8pars_sqlP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z8pars_sqlP11pars_info_tPKc
func F__Z8pars_sqlP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm
func F__Z30pars_info_bind_varchar_literalP11pars_info_tPKcPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy
func F__Z27pars_info_bind_int8_literalP11pars_info_tPKcPKy(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z35dict_stats_persistent_storage_checkb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z35dict_stats_persistent_storage_checkb
func F__Z35dict_stats_persistent_storage_checkb(m *base.Module) int32

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z27dict_stats_update_transientP5trx_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27dict_stats_update_transientP5trx_tP12dict_table_t
func F__Z27dict_stats_update_transientP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z31dict_stats_empty_table_and_saveP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z31dict_stats_empty_table_and_saveP12dict_table_t
func F__Z31dict_stats_empty_table_and_saveP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm
func F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8ReadView4openEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8ReadView4openEP5trx_t
func F__ZN8ReadView4openEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy
func F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm
func F__Z31innobase_fts_check_doc_id_indexPK12dict_table_tPK5TABLEPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt
func F__Z29cmp_dtuple_rec_with_match_lowPK8dtuple_tPKhPK12dict_index_tPKtmPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm
func F__Z11cmp_rec_recPKhS0_PKtS2_PK12dict_index_tbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN9mtr_buf_t4openEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9mtr_buf_t4openEm
func F__ZN9mtr_buf_t4openEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t
func F__Z19page_cur_delete_recP10page_cur_tPKtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t
func F__ZL26rtr_pcur_getnext_from_pathPK8dtuple_t15page_cur_mode_tP9btr_cur_tmmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm
func F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t
func F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t
func F__Z19rtr_page_get_fatherP5mtr_tP9btr_cur_tS2_P9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb
func F__Z17rtr_init_rtr_infoP8rtr_infobP9btr_cur_tP12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t
func F__Z22rtr_check_discard_pageP12dict_index_tP9btr_cur_tP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView
func F__ZL18row_sel_clust_seesPKhRK12dict_index_tPKtRK8ReadView(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t
func F__ZL16sel_set_rec_lockP10btr_pcur_tPKhP12dict_index_tPKtjjP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t
func F__ZL32row_sel_sec_rec_is_for_clust_recPKhP12dict_index_tS0_S2_P9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm
func F__Z37row_sel_convert_mysql_key_to_innobaseP8dtuple_tPhmP12dict_index_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t
func F__ZL27row_sel_reset_old_vers_heapP14row_prebuilt_t(m *base.Module, l0 int32)

//go:linkname F__ZL36row_sel_dequeue_cached_row_for_mysqlPhP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL36row_sel_dequeue_cached_row_for_mysqlPhP14row_prebuilt_t
func F__ZL36row_sel_dequeue_cached_row_for_mysqlPhP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25row_search_idx_cond_checkPhP14row_prebuilt_tPKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25row_search_idx_cond_checkPhP14row_prebuilt_tPKhPKt
func F__ZL25row_search_idx_cond_checkPhP14row_prebuilt_tPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt
func F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL30sel_restore_position_for_mysqlPb14btr_latch_modeP10btr_pcur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL30sel_restore_position_for_mysqlPb14btr_latch_modeP10btr_pcur_tbP5mtr_t
func F__ZL30sel_restore_position_for_mysqlPb14btr_latch_modeP10btr_pcur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z15que_run_threadsP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15que_run_threadsP9que_thr_t
func F__Z15que_run_threadsP9que_thr_t(m *base.Module, l0 int32)

//go:linkname F__ZNK11purge_sys_t8iterator12free_historyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11purge_sys_t8iterator12free_historyEv
func F__ZNK11purge_sys_t8iterator12free_historyEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11purge_sys_t17undo_truncate_tryEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11purge_sys_t17undo_truncate_tryEjj
func F__ZN11purge_sys_t17undo_truncate_tryEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t
func F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN10trx_rseg_t6reinitEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10trx_rseg_t6reinitEj
func F__ZN10trx_rseg_t6reinitEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN8DeadlockL6reportEP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8DeadlockL6reportEP5trx_tb
func F__ZN8DeadlockL6reportEP5trx_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE
func F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z19lock_update_discardPK11buf_block_tmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19lock_update_discardPK11buf_block_tmS1_
func F__Z19lock_update_discardPK11buf_block_tmS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18lock_update_deletePK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18lock_update_deletePK11buf_block_tPKh
func F__Z18lock_update_deletePK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19lock_table_childrenP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19lock_table_childrenP12dict_table_tP5trx_t
func F__Z19lock_table_childrenP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t
func F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL10lock_grantP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10lock_grantP9ib_lock_t
func F__ZL10lock_grantP9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t23lock_mutex_trylock_spinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12dict_table_t23lock_mutex_trylock_spinEv
func F__ZN12dict_table_t23lock_mutex_trylock_spinEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t
func F__Z34lock_clust_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z20lock_trx_handle_waitP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20lock_trx_handle_waitP5trx_t
func F__Z20lock_trx_handle_waitP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F_ungetc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ungetc
func F_ungetc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ungetwc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ungetwc
func F_ungetwc(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32btr_search_update_hash_on_deleteP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_search_update_hash_on_deleteP9btr_cur_t
func F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m *base.Module, l0 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb
func F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t
func F__Z19btr_page_get_fatherP5mtr_tP9btr_cur_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t
func F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17btr_write_autoincP5trx_tP12dict_index_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17btr_write_autoincP5trx_tP12dict_index_tyb
func F__Z17btr_write_autoincP5trx_tP12dict_index_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32)

//go:linkname F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t
func F__Z19btr_page_reorganizeP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t
func F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t
func F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t
func F__Z28btr_insert_on_non_leaf_levelmP12dict_index_tmP8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t
func F__Z21btr_level_list_removeRK11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t
func F__Z16btr_lift_page_upP12dict_index_tP11buf_block_tP9que_thr_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t
func F__ZL29btr_index_rec_validate_reportPKhS0_PK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15fsp_header_initP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fsp_header_initP11fil_space_tjP5mtr_t
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t
func F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb
func F__Z25fseg_free_step_not_headerP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10inode_info9free_segsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10inode_info9free_segsEv
func F__ZN10inode_info9free_segsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK10inode_info10get_unusedEtPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK10inode_info10get_unusedEtPS_
func F__ZNK10inode_info10get_unusedEtPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21fsp_shrink_temp_spacev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21fsp_shrink_temp_spacev
func F__Z21fsp_shrink_temp_spacev(m *base.Module)

//go:linkname F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z27fil_space_create_crypt_data16fil_encryption_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27fil_space_create_crypt_data16fil_encryption_tj
func F__Z27fil_space_create_crypt_data16fil_encryption_tj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_
func F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24fil_crypt_set_thread_cntj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24fil_crypt_set_thread_cntj
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32)

//go:linkname F__Z32fil_space_crypt_close_tablespacePK11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32fil_space_crypt_close_tablespacePK11fil_space_t
func F__Z32fil_space_crypt_close_tablespacePK11fil_space_t(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsIbEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsIbEERS0_RKT_
func F__ZN2ib6loggerlsIbEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb
func F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z17crc32_pwrite_pageiPhjm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z17crc32_pwrite_pageiPhjm
func F__Z17crc32_pwrite_pageiPhjm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh
func F__ZN20fsp_binlog_page_fifo17create_tablespaceEyjjPh(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS
func F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z17get_binlog_headerPKcPhRyRb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17get_binlog_headerPKcPhRyRb
func F__Z17get_binlog_headerPKcPhRyRb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16scan_for_binlogsPKcP13found_binlogsb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16scan_for_binlogsPKcP13found_binlogsb
func F__ZL16scan_for_binlogsPKcP13found_binlogsb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15binlog_recovery23update_page_from_recordEtPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15binlog_recovery23update_page_from_recordEtPKhm
func F__ZN15binlog_recovery23update_page_from_recordEtPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15binlog_recovery13open_cur_fileEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15binlog_recovery13open_cur_fileEv
func F__ZN15binlog_recovery13open_cur_fileEv(m *base.Module) int32

//go:linkname F__ZN23ha_innodb_binlog_readerC2Ebyy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23ha_innodb_binlog_readerC2Ebyy
func F__ZN23ha_innodb_binlog_readerC2Ebyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZL18mlog_decode_varintPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18mlog_decode_varintPKh
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t
func F__ZN10recv_sys_t16recover_deferredERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEERKNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEERP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10recv_sys_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t5clearEv
func F__ZN10recv_sys_t5clearEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t8tmp_freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t8tmp_freeEv
func F__ZN10recv_sys_t8tmp_freeEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t15garbage_collectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10recv_sys_t15garbage_collectEv
func F__ZN10recv_sys_t15garbage_collectEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t13wait_for_poolEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10recv_sys_t13wait_for_poolEm
func F__ZN10recv_sys_t13wait_for_poolEm(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t6rewindEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t6rewindEPKhS1_
func F__ZN10recv_sys_t6rewindEPKhS1_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t10parse_initE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t10parse_initE9page_id_t
func F__ZN10recv_sys_t10parse_initE9page_id_t(m *base.Module, l0 int64)

//go:linkname F__ZNK10recv_sys_t21parse_store_if_existsEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10recv_sys_t21parse_store_if_existsEj
func F__ZNK10recv_sys_t21parse_store_if_existsEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm
func F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__ZN10recv_sys_t9parse_oomEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10recv_sys_t9parse_oomEv
func F__ZN10recv_sys_t9parse_oomEv(m *base.Module)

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

//go:linkname F__ZNK10recv_sys_t15report_progressEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10recv_sys_t15report_progressEv
func F__ZNK10recv_sys_t15report_progressEv(m *base.Module)

//go:linkname F__ZN10recv_sys_t14set_corrupt_fsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t14set_corrupt_fsEv
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module)

//go:linkname F__ZL15log_set_corruptv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_set_corruptv
func F__ZL15log_set_corruptv(m *base.Module)

//go:linkname F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh
func F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZL19log_sort_flush_listvE3_x24_0PP10buf_page_tEEbT1_S7_T0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZL19log_sort_flush_listvE3_x24_0PP10buf_page_tEEbT1_S7_T0_
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZL19log_sort_flush_listvE3_x24_0PP10buf_page_tEEbT1_S7_T0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11fil_space_t13set_corruptedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11fil_space_t13set_corruptedEv
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32

//go:linkname F__Z13fil_space_getj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13fil_space_getj
func F__Z13fil_space_getj(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11fil_space_t9flush_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11fil_space_t9flush_lowEv
func F__ZN11fil_space_t9flush_lowEv(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t16prepare_acquiredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11fil_space_t16prepare_acquiredEv
func F__ZN11fil_space_t16prepare_acquiredEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb
func F__ZL27fil_space_extend_must_retryP11fil_space_tP10fil_node_tjPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb
func F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN11fil_space_t10read_page0EPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11fil_space_t10read_page0EPKhb
func F__ZN11fil_space_t10read_page0EPKhb(m *base.Module, l0 int32)

//go:linkname F__Z33fil_space_set_recv_size_and_flagsjjj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z33fil_space_set_recv_size_and_flagsjjj
func F__Z33fil_space_set_recv_size_and_flagsjjj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11fil_space_t5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t5closeEv
func F__ZN11fil_space_t5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t10reopen_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11fil_space_t10reopen_allEv
func F__ZN11fil_space_t10reopen_allEv(m *base.Module)

//go:linkname F__Z30fil_set_max_space_id_if_biggerj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30fil_set_max_space_id_if_biggerj
func F__Z30fil_set_max_space_id_if_biggerj(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_close_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20fil_close_tablespacej
func F__Z20fil_close_tablespacej(m *base.Module, l0 int32)

//go:linkname F__ZN14RemoteDatafileD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14RemoteDatafileD2Ev
func F__ZN14RemoteDatafileD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z21innodb_io_slots_statsN5tpool10aio_opcodeEP23innodb_async_io_stats_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21innodb_io_slots_statsN5tpool10aio_opcodeEP23innodb_async_io_stats_t
func F__Z21innodb_io_slots_statsN5tpool10aio_opcodeEP23innodb_async_io_stats_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19os_file_read_stringP8_IO_FILEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_read_stringP8_IO_FILEPcm
func F__Z19os_file_read_stringP8_IO_FILEPcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z14os_file_statusPKcPbP14os_file_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14os_file_statusPKcPbP14os_file_type_t
func F__Z14os_file_statusPKcPbP14os_file_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30os_file_handle_error_cond_exitPKcS0_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL30os_file_handle_error_cond_exitPKcS0_bb
func F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z19os_file_create_funcPKc16os_file_create_tmbPb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19os_file_create_funcPKc16os_file_create_tmbPb
func F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z29os_file_delete_if_exists_funcPKcPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z29os_file_delete_if_exists_funcPKcPb
func F__Z29os_file_delete_if_exists_funcPKcPb(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z16os_file_truncatePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_truncatePKciyb
func F__Z16os_file_truncatePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__Z21os_aio_pending_writesv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21os_aio_pending_writesv
func F__Z21os_aio_pending_writesv(m *base.Module) int32

//go:linkname F__Z34os_aio_wait_until_no_pending_readsb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34os_aio_wait_until_no_pending_readsb
func F__Z34os_aio_wait_until_no_pending_readsb(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv
func F__ZN5tpool5cacheINS_5aiocbELb1EE3getEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10fil_node_t10read_page0EPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10fil_node_t10read_page0EPKhb
func F__ZN10fil_node_t10read_page0EPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_
func F__Z32buf_flush_relocate_on_flush_listP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_page_t5flushEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10buf_page_t5flushEP11fil_space_t
func F__ZN10buf_page_t5flushEP11fil_space_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20buf_flush_list_spaceP11fil_space_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_list_spaceP11fil_space_tPm
func F__Z20buf_flush_list_spaceP11fil_space_tPm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22buf_flush_discard_pageP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22buf_flush_discard_pageP10buf_page_t
func F__ZL22buf_flush_discard_pageP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t12write_binlogE9page_id_ttPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12write_binlogE9page_id_ttPKvm
func F__ZN5mtr_t12write_binlogE9page_id_ttPKvm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNK10buf_pool_t16print_flush_infoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK10buf_pool_t16print_flush_infoEv
func F__ZNK10buf_pool_t16print_flush_infoEv(m *base.Module)

//go:linkname F__Z20buf_flush_sync_batchyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_sync_batchyb
func F__Z20buf_flush_sync_batchyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZL15buf_flush_spacej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15buf_flush_spacej
func F__ZL15buf_flush_spacej(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm
func F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t13commit_shrinkER11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t13commit_shrinkER11fil_space_tj
func F__ZN5mtr_t13commit_shrinkER11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9mtr_buf_t4pushIPhEET_j github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9mtr_buf_t4pushIPhEET_j
func F__ZN9mtr_buf_t4pushIPhEET_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t4freeERK11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t4freeERK11fil_space_tj
func F__ZN5mtr_t4freeERK11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z24page_dir_find_owner_slotPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24page_dir_find_owner_slotPKh
func F__Z24page_dir_find_owner_slotPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb
func F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t
func F__Z21btr_pcur_move_to_prevP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t
func F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t
func F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21dict_load_tablespacesPKNSt3__23setIjNS_4lessIjEENS_9allocatorIjEEEEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21dict_load_tablespacesPKNSt3__23setIjNS_4lessIjEENS_9allocatorIjEEEEb
func F__Z21dict_load_tablespacesPKNSt3__23setIjNS_4lessIjEENS_9allocatorIjEEEEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25dict_sys_tables_rec_checkPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL25dict_sys_tables_rec_checkPKh
func F__ZL25dict_sys_tables_rec_checkPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_
func F__ZL24dict_sys_tables_rec_readPKhbP5mtr_tPyPjS4_S4_S4_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z20dict_tf_to_fsp_flagsj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20dict_tf_to_fsp_flagsj
func F__Z20dict_tf_to_fsp_flagsj(m *base.Module, l0 int32) int32

//go:linkname F__Z31dict_get_and_save_data_dir_pathP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z31dict_get_and_save_data_dir_pathP12dict_table_t
func F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE
func F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z21dict_load_table_on_idy17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21dict_load_table_on_idy17dict_err_ignore_t
func F__Z21dict_load_table_on_idy17dict_err_ignore_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__Z11mdl_releaseP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11mdl_releaseP3THDP10MDL_ticket
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN10dict_stats5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10dict_stats5closeEv
func F__ZN10dict_stats5closeEv(m *base.Module, l0 int32)

//go:linkname F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t
func F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t
func F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt
func F__ZL22row_log_table_apply_opP9que_thr_tmP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_PKhS8_Pt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t
func F__Z13row_log_applyP5trx_tP12dict_index_tP5TABLEP16ut_stage_alter_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm
func F__Z27rec_get_converted_size_compPK12dict_index_tPK8dtuple_tPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t
func F__Z25rec_copy_prefix_to_dtupleP8dtuple_tPKhPK12dict_index_tmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL16rec_validate_oldPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16rec_validate_oldPKh
func F__ZL16rec_validate_oldPKh(m *base.Module, l0 int32) int32

//go:linkname F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t
func F__Z9rec_printP8_IO_FILEPKhPK12dict_index_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_fscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_fscanf
func F_fscanf(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15buf_dump_status15status_severityPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15buf_dump_status15status_severityPKcz
func F__ZL15buf_dump_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL22buf_dump_generate_pathPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL22buf_dump_generate_pathPcm
func F__ZL22buf_dump_generate_pathPcm(m *base.Module, l0 int32)

//go:linkname F__ZL15buf_load_status15status_severityPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15buf_load_status15status_severityPKcz
func F__ZL15buf_load_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEP9page_id_tLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEP9page_id_tLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEP9page_id_tLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN15page_hash_latch15write_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15page_hash_latch15write_lock_waitEv
func F__ZN15page_hash_latch15write_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z13buf_is_zeroesN3st_4spanIKhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13buf_is_zeroesN3st_4spanIKhEE
func F__Z13buf_is_zeroesN3st_4spanIKhEE(m *base.Module, l0 int32) int32

//go:linkname F__Z18buf_zip_decompressP11buf_block_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18buf_zip_decompressP11buf_block_tb
func F__Z18buf_zip_decompressP11buf_block_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL12buf_relocateP10buf_page_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12buf_relocateP10buf_page_tS0_
func F__ZL12buf_relocateP10buf_page_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj
func F__ZN9range_set19remove_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z20buf_refresh_io_statsv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20buf_refresh_io_statsv
func F__Z20buf_refresh_io_statsv(m *base.Module)

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__ZL27buf_LRU_scan_and_free_blockm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27buf_LRU_scan_and_free_blockm
func F__ZL27buf_LRU_scan_and_free_blockm(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_add_blockP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17buf_LRU_add_blockP10buf_page_tb
func F__Z17buf_LRU_add_blockP10buf_page_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23buf_unzip_LRU_add_blockP11buf_block_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23buf_unzip_LRU_add_blockP11buf_block_tm
func F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL16buf_LRU_old_initv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16buf_LRU_old_initv
func F__ZL16buf_LRU_old_initv(m *base.Module)

//go:linkname F__ZN10buf_page_t10make_youngEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10buf_page_t10make_youngEv
func F__ZN10buf_page_t10make_youngEv(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_page_tC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_page_tC2ERKS_
func F__ZN10buf_page_tC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb
func F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m *base.Module, l0 int32)

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj
func F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24buf_LRU_old_ratio_updatejb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24buf_LRU_old_ratio_updatejb
func F__Z24buf_LRU_old_ratio_updatejb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_
func F__Z25srv_printf_innodb_monitorP8_IO_FILEmPmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11log_get_lsnv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11log_get_lsnv
func F__Z11log_get_lsnv(m *base.Module) int64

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

//go:linkname F__Z9srv_startb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9srv_startb
func F__Z9srv_startb(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE
func F__ZNSt3__26__treeIjNS_4lessIjEENS_9allocatorIjEEE7destroyEPNS_11__tree_nodeIjPvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15innodb_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15innodb_shutdownv
func F__Z15innodb_shutdownv(m *base.Module)

//go:linkname F__Z26srv_get_meta_data_filenameP12dict_table_tPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26srv_get_meta_data_filenameP12dict_table_tPcm
func F__Z26srv_get_meta_data_filenameP12dict_table_tPcm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN5trx_t14commit_persistEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t14commit_persistEv
func F__ZN5trx_t14commit_persistEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZL13trx_start_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL13trx_start_lowP5trx_tb
func F__ZL13trx_start_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z31trx_start_if_not_started_xa_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31trx_start_if_not_started_xa_lowP5trx_tb
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22trx_start_internal_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22trx_start_internal_lowP5trx_tb
func F__Z22trx_start_internal_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZN10TrxFactory4initEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TrxFactory4initEP5trx_t
func F__ZN10TrxFactory4initEP5trx_t(m *base.Module, l0 int32)

//go:linkname F__ZL24fts_query_process_doc_idP11fts_query_tyf github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24fts_query_process_doc_idP11fts_query_tyf
func F__ZL24fts_query_process_doc_idP11fts_query_tyf(m *base.Module, l0 int32, l1 int64, l2 float32) int32

//go:linkname F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t
func F__ZL30fts_query_add_word_to_documentP11fts_query_tyPK12fts_string_t(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t
func F__Z21row_quiesce_set_stateP12dict_table_t12ib_quiesce_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17thd_innodb_tmpdirP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17thd_innodb_tmpdirP3THD
func F__Z17thd_innodb_tmpdirP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z15dtype_get_mblenmmPjS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15dtype_get_mblenmmPjS_
func F__Z15dtype_get_mblenmmPjS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21innobase_next_autoincyyyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21innobase_next_autoincyyyyy
func F__Z21innobase_next_autoincyyyyy(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase15statistics_initEP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11ha_innobase15statistics_initEP12dict_table_tb
func F__ZN11ha_innobase15statistics_initEP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11ha_innobase4openEPKcij github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11ha_innobase4openEPKcij
func F__ZN11ha_innobase4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11ib_senderrfP3THD14ib_log_level_tjz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11ib_senderrfP3THD14ib_log_level_tjz
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb
func F__Z17ib_push_frm_errorP3THDP12dict_table_tP5TABLEmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19create_table_info_t20prepare_create_tableEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19create_table_info_t20prepare_create_tableEPKcb
func F__ZN19create_table_info_t20prepare_create_tableEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19create_table_info_t12create_tableEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19create_table_info_t12create_tableEbb
func F__ZN19create_table_info_t12create_tableEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE
func F__ZN19create_table_info_t24create_table_update_dictEP12dict_table_tP5trx_tRK14HA_CREATE_INFORK5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t
func F__Z28innobase_mysql_fts_get_tokenPK15charset_info_stPKhS3_P12fts_string_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function
func F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11ha_innobase13general_fetchEPhjj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11ha_innobase13general_fetchEPhjj
func F__ZN11ha_innobase13general_fetchEPhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_
func F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP12dict_v_col_tNS_4lessIS2_EE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZL15innobase_commitP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15innobase_commitP3THDb
func F__ZL15innobase_commitP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Tablespace8set_pathEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Tablespace8set_pathEPKc
func F__ZN10Tablespace8set_pathEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL27innodb_monitor_valid_bynamePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL27innodb_monitor_valid_bynamePKc
func F__ZL27innodb_monitor_valid_bynamePKc(m *base.Module, l0 int32) int32

//go:linkname F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t
func F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE
func F__Z30innobase_allocate_row_for_vcolP3THDPK12dict_index_tPP16mem_block_info_tPP5TABLEP12VCOL_STORAGE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE
func F__Z26innobase_free_row_for_vcolP12VCOL_STORAGE(m *base.Module, l0 int32)

//go:linkname F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb
func F__Z27innobase_get_computed_valueP8dtuple_tPK12dict_v_col_tPK12dict_index_tPP16mem_block_info_tS8_PK12dict_field_tP3THDP5TABLEPhPK12dict_table_tPK5upd_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z7ib_errfP3THD14ib_log_level_tjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z7ib_errfP3THD14ib_log_level_tjPKcz
func F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z24innodb_decryption_failedP3THDP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24innodb_decryption_failedP3THDP12dict_table_t
func F__Z24innodb_decryption_failedP3THDP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN6ha_seq8rnd_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6ha_seq8rnd_nextEPh
func F__ZN6ha_seq8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7ha_tina12chain_appendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7ha_tina12chain_appendEv
func F__ZN7ha_tina12chain_appendEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL10free_shareP13st_tina_share github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL10free_shareP13st_tina_share
func F__ZL10free_shareP13st_tina_share(m *base.Module, l0 int32) int32

//go:linkname F_myrg_close github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_myrg_close
func F_myrg_close(m *base.Module, l0 int32) int32

//go:linkname F__myrg_init_queue github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__myrg_init_queue
func F__myrg_init_queue(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__myrg_mi_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__myrg_mi_read_record
func F__myrg_mi_read_record(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO
func F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_
func F__ZNK17Field_assoc_array20copy_and_convert_keyERK6StringPS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Assoc_array_dataD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Assoc_array_dataD2Ev
func F__ZN16Assoc_array_dataD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String
func F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Inet49to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Inet49to_stringEPcm
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt24store_fbt_null_with_warnERKNS3_8Fbt_nullERK13ErrConvString(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket
func F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11MDL_context16try_acquire_lockEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context16try_acquire_lockEP11MDL_request
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type
func F__ZN10MDL_ticket14downgrade_lockE13enum_mdl_type(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context27release_transactional_locksEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context27release_transactional_locksEP3THD
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z21trans_commit_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21trans_commit_implicitP3THD
func F__Z21trans_commit_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19trans_rollback_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19trans_rollback_stmtP3THD
func F__Z19trans_rollback_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb
func F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10JOIN_CACHE12join_recordsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10JOIN_CACHE12join_recordsEb
func F__ZN10JOIN_CACHE12join_recordsEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10JOIN_CACHE11check_matchEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10JOIN_CACHE11check_matchEPh
func F__ZN10JOIN_CACHE11check_matchEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17JOIN_CACHE_HASHED4initEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17JOIN_CACHE_HASHED4initEb
func F__ZN17JOIN_CACHE_HASHED4initEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate
func F__ZN7handler27multi_range_read_info_constEjP15st_range_seq_ifPvjPjS3_yP13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int64

//go:linkname F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate
func F__ZN10DsMrr_impl15choose_mrr_implEjyPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE
func F__Z26fix_list_after_tbl_changesP13st_select_lexP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_
func F__ZL17set_emb_join_nestP4ListI10TABLE_LISTEPS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD
func F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26join_tab_execution_startupP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26join_tab_execution_startupP13st_join_table
func F__Z26join_tab_execution_startupP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE
func F__Z24find_matching_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25free_sysvar_table_optionsP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25free_sysvar_table_optionsP25st_ha_create_table_option
func F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m *base.Module, l0 int32)

//go:linkname F__ZN25Expression_cache_tmptableD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN25Expression_cache_tmptableD2Ev
func F__ZN25Expression_cache_tmptableD2Ev(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN11Json_writer10add_memberEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer10add_memberEPKcm
func F__ZN11Json_writer10add_memberEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Json_writer6add_llEx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Json_writer6add_llEx
func F__ZN11Json_writer6add_llEx(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer7add_ullEy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer7add_ullEy
func F__ZN11Json_writer7add_ullEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer8add_sizeEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer8add_sizeEx
func F__ZN11Json_writer8add_sizeEx(m *base.Module, l0 int32, l1 int64)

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

//go:linkname F__ZN11Json_writer7add_strERK6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Json_writer7add_strERK6String
func F__ZN11Json_writer7add_strERK6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid
func F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN21rpl_binlog_state_base11load_nolockEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN21rpl_binlog_state_base11load_nolockEPS_
func F__ZN21rpl_binlog_state_base11load_nolockEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Gtid_index_base10alloc_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Gtid_index_base10alloc_pageEv
func F__ZN15Gtid_index_base10alloc_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Explain_node24print_explain_json_cacheEP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Explain_node24print_explain_json_cacheEP11Json_writerb
func F__ZN12Explain_node24print_explain_json_cacheEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb
func F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL10write_itemP11Json_writerP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL10write_itemP11Json_writerP4Item
func F__ZL10write_itemP11Json_writerP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN25Explain_aggr_window_funcs18print_json_membersEP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN25Explain_aggr_window_funcs18print_json_membersEP11Json_writerb
func F__ZN25Explain_aggr_window_funcs18print_json_membersEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb
func F__ZN18Explain_basic_join26print_explain_json_internsEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Explain_update13print_explainEP13Explain_queryP18select_result_sinkhb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Explain_update13print_explainEP13Explain_queryP18select_result_sinkhb
func F__ZN14Explain_update13print_explainEP13Explain_queryP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb
func F__ZNK19Lex_exact_collation41raise_if_conflicts_with_context_collationERK21Lex_context_collationb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation
func F__ZN38Lex_exact_charset_opt_extended_collate32merge_context_collation_overrideEP8Sql_usedRK24Charset_collation_map_stRK21Lex_context_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm
func F__ZN24Charset_collation_map_st9from_textERK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19DTCollation_numeric9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19DTCollation_numeric9singletonEv
func F__ZN19DTCollation_numeric9singletonEv(m *base.Module) int32

//go:linkname F__ZNK12Type_handler26is_traditional_scalar_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler26is_traditional_scalar_typeEv
func F__ZNK12Type_handler26is_traditional_scalar_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK9Timestamp9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Timestamp9to_nativeEP6Nativej
func F__ZNK9Timestamp9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5VSec9C2EP3THDP4ItemPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5VSec9C2EP3THDP4ItemPKcy
func F__ZN5VSec9C2EP3THDP4ItemPKcy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj
func F__ZN19Interval_DDhhmmssffC2EP3THDPN8Temporal6StatusEbP4Itemm17time_round_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item
func F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim
func F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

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

//go:linkname F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum
func F__ZNK12Type_handler30Item_func_or_sum_illegal_paramEPK16Item_func_or_sum(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt
func F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt
func F__ZL18new_Field_datetimeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN4DateC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4DateC2EP3THDP4Item
func F__ZN4DateC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb
func F__ZNK26Type_handler_string_result23Item_temporal_precisionEP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Type_handler33partition_field_check_result_typeEP4Item11Item_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Type_handler33partition_field_check_result_typeEP4Item11Item_result
func F__ZN12Type_handler33partition_field_check_result_typeEP4Item11Item_result(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD
func F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item
func F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17tdc_release_shareP11TABLE_SHARE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17tdc_release_shareP11TABLE_SHARE
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32)

//go:linkname F__ZL26tdc_delete_share_from_hashP11TDC_element github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL26tdc_delete_share_from_hashP11TDC_element
func F__ZL26tdc_delete_share_from_hashP11TDC_element(m *base.Module, l0 int32)

//go:linkname F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE
func F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11TDC_element5flushEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TDC_element5flushEP3THDb
func F__ZN11TDC_element5flushEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv
func F__ZN22Frame_n_rows_preceding23move_cursor_if_possibleEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Frame_range_n_top18walk_till_non_peerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Frame_range_n_top18walk_till_non_peerEv
func F__ZN17Frame_range_n_top18walk_till_non_peerEv(m *base.Module, l0 int32)

//go:linkname F__ZN23Frame_positional_cursor21save_positional_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN23Frame_positional_cursor21save_positional_valueEv
func F__ZN23Frame_positional_cursor21save_positional_valueEv(m *base.Module, l0 int32)

//go:linkname F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv
func F__ZN17Frame_scan_cursor30compute_values_for_current_rowEv(m *base.Module, l0 int32)

//go:linkname F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid
func F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN19sequence_definition16check_and_adjustEP3THDbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN19sequence_definition16check_and_adjustEP3THDbb
func F__ZN19sequence_definition16check_and_adjustEP3THDbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb
func F__ZN19sequence_definition23prepare_sequence_fieldsEP4ListI12Create_fieldEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19sequence_definition5writeEP5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19sequence_definition5writeEP5TABLEb
func F__ZN19sequence_definition5writeEP5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD20open_temporary_tableEP10TABLE_LIST
func F__ZN3THD20open_temporary_tableEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14backup_log_ddlPK15backup_log_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14backup_log_ddlPK15backup_log_info
func F__Z14backup_log_ddlPK15backup_log_info(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer14add_table_nameEPK13st_join_table
func F__ZN11Json_writer14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy
func F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZNK9XID_STATE14er_xaer_rmfailEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9XID_STATE14er_xaer_rmfailEv
func F__ZNK9XID_STATE14er_xaer_rmfailEv(m *base.Module, l0 int32)

//go:linkname F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_
func F__ZN13ha_json_table18fill_column_valuesEP3THDPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb
func F__ZN25Table_function_json_table17fix_after_pulloutEP10TABLE_LISTP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr
func F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st
func F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Sql_pathaSERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Sql_pathaSERKS_
func F__ZN8Sql_pathaSERKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Sql_path3setEOS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8Sql_path3setEOS_
func F__ZN8Sql_path3setEOS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10MYSQLparseP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z10MYSQLparseP3THD
func F__Z10MYSQLparseP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z8ORAparseP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z8ORAparseP3THD
func F__Z8ORAparseP3THD(m *base.Module, l0 int32) int32
