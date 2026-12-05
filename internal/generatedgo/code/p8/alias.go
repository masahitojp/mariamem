package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	_ "unsafe"
)

//go:linkname F___pthread_self_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_self_internal
func F___pthread_self_internal(m *base.Module) int32

//go:linkname F___pthread_mutex_trylock github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___pthread_mutex_trylock
func F___pthread_mutex_trylock(m *base.Module, l0 int32) int32

//go:linkname F_strlen github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strlen
func F_strlen(m *base.Module, l0 int32) int32

//go:linkname F___wasi_clock_time_get github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_clock_time_get
func F___wasi_clock_time_get(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F___wasi_fd_read github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_read
func F___wasi_fd_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wasi_fd_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_fd_write
func F___wasi_fd_write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_callback_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wasi_callback_signal
func F___wasi_callback_signal(m *base.Module, l0 int32)

//go:linkname F___wasi_thread_signal github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasi_thread_signal
func F___wasi_thread_signal(m *base.Module, l0 int32)

//go:linkname F___wasilibc_futex_wake_wasix github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wasilibc_futex_wake_wasix
func F___wasilibc_futex_wake_wasix(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F_strerror github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strerror
func F_strerror(m *base.Module, l0 int32) int32

//go:linkname F_memchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_memchr
func F_memchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F___lseek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___lseek
func F___lseek(m *base.Module, l0 int32, l1 int64, l2 int32) int64

//go:linkname F_fprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fprintf
func F_fprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sbrk github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sbrk
func F_sbrk(m *base.Module, l0 int32) int32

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

//go:linkname F_getcwd github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getcwd
func F_getcwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_qsort
func F_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_stat
func F_stat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_rmdir github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rmdir
func F_rmdir(m *base.Module, l0 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_fputc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fputc
func F_fputc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mariamem_init_mark github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mariamem_init_mark
func F_mariamem_init_mark(m *base.Module, l0 int32)

//go:linkname F___wrap_open github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___wrap_open
func F___wrap_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_pread github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_pread
func F___wrap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wrap_pwrite
func F___wrap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___wrap_free
func F___wrap_free(m *base.Module, l0 int32)

//go:linkname F___wrap_posix_memalign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_posix_memalign
func F___wrap_posix_memalign(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___wrap_mmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_mmap
func F___wrap_mmap(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___wrap_munmap github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_munmap
func F___wrap_munmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___wrap_realloc
func F___wrap_realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wrap_pthread_create github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_pthread_create
func F___wrap_pthread_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___abort_message github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___abort_message
func F___abort_message(m *base.Module, l0 int32, l1 int32)

//go:linkname F___dynamic_cast github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___dynamic_cast
func F___dynamic_cast(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Unwind_CallPersonality github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Unwind_CallPersonality
func F__Unwind_CallPersonality(m *base.Module, l0 int32)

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

//go:linkname F___cxa_increment_exception_refcount github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_increment_exception_refcount
func F___cxa_increment_exception_refcount(m *base.Module, l0 int32)

//go:linkname F___cxa_current_primary_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___cxa_current_primary_exception
func F___cxa_current_primary_exception(m *base.Module) int32

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

//go:linkname F__ZSt11__terminatePFvvE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt11__terminatePFvvE
func F__ZSt11__terminatePFvvE(m *base.Module, l0 int32)

//go:linkname F__Znwm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Znwm
func F__Znwm(m *base.Module, l0 int32) int32

//go:linkname F__ZnwmRKSt9nothrow_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZnwmRKSt9nothrow_t
func F__ZnwmRKSt9nothrow_t(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F___cxa_guard_release github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_guard_release
func F___cxa_guard_release(m *base.Module, l0 int32)

//go:linkname F___cxa_guard_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___cxa_guard_abort
func F___cxa_guard_abort(m *base.Module, l0 int32)

//go:linkname F___uflow github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___uflow
func F___uflow(m *base.Module, l0 int32) int32

//go:linkname F___intscan github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___intscan
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F_strtoll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strtoll
func F_strtoll(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wcschr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wcschr
func F_wcschr(m *base.Module, l0 int32) int32

//go:linkname F_fputwc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fputwc
func F_fputwc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_swprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_swprintf
func F_swprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt11logic_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt11logic_errorC2EPKc
func F__ZNSt11logic_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt13runtime_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt13runtime_errorC2EPKc
func F__ZNSt13runtime_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6appendEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE7replaceEmmPKwm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6insertEmmw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9__grow_byB8ne200100Emmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE9push_backEw(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_
func F__ZNSt3__2plIcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_RKS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_
func F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPFlPKcPPciEEET_RKS7_RKT0_PmiT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc
func F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_
func F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__29to_stringEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__29to_stringEj
func F__ZNSt3__29to_stringEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__29to_stringEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__29to_stringEy
func F__ZNSt3__29to_stringEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZNKSt3__212__do_message7messageEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNKSt3__212__do_message7messageEi
func F__ZNKSt3__212__do_message7messageEi(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F___pthread_rwlock_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_rwlock_unlock
func F___pthread_rwlock_unlock(m *base.Module, l0 int32)

//go:linkname F___pthread_rwlock_tryrdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___pthread_rwlock_tryrdlock
func F___pthread_rwlock_tryrdlock(m *base.Module, l0 int32) int32

//go:linkname F___pthread_rwlock_rdlock github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___pthread_rwlock_rdlock
func F___pthread_rwlock_rdlock(m *base.Module, l0 int32)

//go:linkname F_sysconf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sysconf
func F_sysconf(m *base.Module, l0 int32) int32

//go:linkname F_clock_nanosleep github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_clock_nanosleep
func F_clock_nanosleep(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt13exception_ptrD2Ev
func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZSt17rethrow_exceptionSt13exception_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZSt17rethrow_exceptionSt13exception_ptr
func F__ZSt17rethrow_exceptionSt13exception_ptr(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26threadD2Ev
func F__ZNSt3__26threadD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26thread4joinEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26thread4joinEv
func F__ZNSt3__26thread4joinEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev
func F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__215__thread_structD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215__thread_structD2Ev
func F__ZNSt3__215__thread_structD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__218condition_variable10notify_oneEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__218condition_variable10notify_oneEv
func F__ZNSt3__218condition_variable10notify_oneEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable10notify_allEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__218condition_variable10notify_allEv
func F__ZNSt3__218condition_variable10notify_allEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE
func F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex8try_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__25mutex8try_lockEv
func F__ZNSt3__25mutex8try_lockEv(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv
func F__ZNSt3__25dequeINS_10shared_ptrI7SessionEENS_9allocatorIS3_EEE19__add_back_capacityEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_
func F__ZNSt3__26threadC2IZN7Manager12scheduleKillERKNS_10shared_ptrI7SessionEEEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOSA_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Session7closeIOEi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7Session7closeIOEi
func F__ZN7Session7closeIOEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager22retirePeerOutputLockedEP7Session github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7Manager22retirePeerOutputLockedEP7Session
func F__ZN7Manager22retirePeerOutputLockedEP7Session(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm
func F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm
func F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_my_atof github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_atof
func F_my_atof(m *base.Module, l0 int32) float64

//go:linkname F_my_strxfrm_pad_desc_and_reverse github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_strxfrm_pad_desc_and_reverse
func F_my_strxfrm_pad_desc_and_reverse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_wildcmp_mb2_or_mb4_general_ci_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_wildcmp_mb2_or_mb4_general_ci_impl
func F_my_wildcmp_mb2_or_mb4_general_ci_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_my_hash_sort_utf16_nopad_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_hash_sort_utf16_nopad_bin
func F_my_hash_sort_utf16_nopad_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_coll_lexem_next github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_coll_lexem_next
func F_my_coll_lexem_next(m *base.Module, l0 int32)

//go:linkname F_my_coll_parser_scan_character_list github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_coll_parser_scan_character_list
func F_my_coll_parser_scan_character_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_info_init
func F_my_uca_info_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_coll_parser_scan_shift_sequence github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_coll_parser_scan_shift_sequence
func F_my_coll_parser_scan_shift_sequence(m *base.Module, l0 int32) int32

//go:linkname F_my_uca_scanner_next_generic github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_generic
func F_my_uca_scanner_next_generic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_scanner_next_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_ucs2
func F_my_uca_scanner_next_ucs2(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_strnxfrm_onelevel_utf8mb3
func F_my_uca_strnxfrm_onelevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_uca_scanner_next_no_contractions_utf8mb3
func F_my_uca_scanner_next_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3
func F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_my_uca_scanner_next_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_utf8mb4
func F_my_uca_scanner_next_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnncollsp_onelevel_utf8mb4
func F_my_uca_strnncollsp_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_no_contractions_utf8mb4
func F_my_uca_scanner_next_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_utf32
func F_my_uca_scanner_next_utf32(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnncollsp_nchars_onelevel_utf32
func F_my_uca_strnncollsp_nchars_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_scanner_next_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_utf16
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_strnncollsp_nchars_onelevel_utf16
func F_my_uca_strnncollsp_nchars_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_strnxfrm_mb_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strnxfrm_mb_internal
func F_my_strnxfrm_mb_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F_my_wildcmp_mb_bin_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_wildcmp_mb_bin_impl
func F_my_wildcmp_mb_bin_impl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F_my_realpath github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_realpath
func F_my_realpath(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_socket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_socket
func F_socket(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_connect
func F_connect(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unpack_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_unpack_dirname
func F_unpack_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unpack_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_unpack_filename
func F_unpack_filename(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_interval_timer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_interval_timer
func F_my_interval_timer(m *base.Module) int64

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_once_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_once_alloc
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_once_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_once_strdup
func F_my_once_strdup(m *base.Module, l0 int32) int32

//go:linkname F_my_once_memdup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_once_memdup
func F_my_once_memdup(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_strmake_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake_root
func F_strmake_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_memdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_memdup_root
func F_memdup_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_insert_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_insert_dynamic
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_pop_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pop_dynamic
func F_pop_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_freeze_size github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_freeze_size
func F_freeze_size(m *base.Module, l0 int32)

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

//go:linkname F_my_hash_first_from_hash_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_first_from_hash_value
func F_my_hash_first_from_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_insert
func F_my_hash_insert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_hash_iterate
func F_my_hash_iterate(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_strxmov github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_strxmov
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcasecmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_strcasecmp
func F_strcasecmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_fstat github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fstat
func F_fstat(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_dirend github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_dirend
func F_my_dirend(m *base.Module, l0 int32)

//go:linkname F_my_dir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_dir
func F_my_dir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_open github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_open
func F_my_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_close github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_close
func F_my_close(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_read
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_init_state_maps github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_init_state_maps
func F_init_state_maps(m *base.Module, l0 int32) int32

//go:linkname F_get_collation_number github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_get_collation_number
func F_get_collation_number(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_read_charset_file github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_read_charset_file
func F_my_read_charset_file(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_get_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_get_charset
func F_get_charset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_collation_get_by_name github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_collation_get_by_name
func F_my_collation_get_by_name(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_resolve_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_resolve_charset
func F_resolve_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

//go:linkname F_my_thread_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_thread_init
func F_my_thread_init(m *base.Module) int32

//go:linkname F_set_mysys_var github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_set_mysys_var
func F_set_mysys_var(m *base.Module, l0 int32)

//go:linkname F_my_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_malloc
func F_my_malloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_realloc
func F_my_realloc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_strdup
func F_my_strdup(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_strndup github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_strndup
func F_my_strndup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_string_repertoire github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_string_repertoire
func F_my_string_repertoire(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_strstr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_strstr
func F_strstr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_vsnprintf_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_vsnprintf_ex
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_vsnprintf
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_sscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sscanf
func F_sscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_aes_crypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_aes_crypt
func F_my_aes_crypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_CheckCertCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_CheckCertCRL
func F_CheckCertCRL(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_IsTLS github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_IsTLS
func F_IsTLS(m *base.Module, l0 int32) int32

//go:linkname F_IsAtLeastTLSv1_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_IsAtLeastTLSv1_3
func F_IsAtLeastTLSv1_3(m *base.Module, l0 int32) int32

//go:linkname F_AllocateSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_AllocateSuites
func F_AllocateSuites(m *base.Module, l0 int32) int32

//go:linkname F_InitSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitSuites
func F_InitSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32)

//go:linkname F_InitSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_InitSSL_Ctx
func F_InitSSL_Ctx(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_FreeSSL_Ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_FreeSSL_Ctx
func F_FreeSSL_Ctx(m *base.Module, l0 int32)

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_InitHandshakeHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_InitHandshakeHashes
func F_InitHandshakeHashes(m *base.Module, l0 int32) int32

//go:linkname F_Free_HS_Hashes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_Free_HS_Hashes
func F_Free_HS_Hashes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeArrays github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_FreeArrays
func F_FreeArrays(m *base.Module, l0 int32, l1 int32)

//go:linkname F_LowResTimer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_LowResTimer
func F_LowResTimer(m *base.Module) int32

//go:linkname F_HashRaw github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_HashRaw
func F_HashRaw(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_HashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_HashOutput
func F_HashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_CheckAvailableSize github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_CheckAvailableSize
func F_CheckAvailableSize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_MatchDomainName github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MatchDomainName
func F_MatchDomainName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AddPacketInfo github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_AddPacketInfo
func F_AddPacketInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_ChachaAEADEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ChachaAEADEncrypt
func F_ChachaAEADEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_BuildMsgOrHashOutput github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildMsgOrHashOutput
func F_BuildMsgOrHashOutput(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_SendData github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendData
func F_SendData(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetErrorString
func F_SetErrorString(m *base.Module, l0 int32, l1 int32)

//go:linkname F_GetCipherNameIana github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_GetCipherNameIana
func F_GetCipherNameIana(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_CompareSuites github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_CompareSuites
func F_CompareSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_TLSX_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_FreeAll
func F_TLSX_FreeAll(m *base.Module, l0 int32, l1 int32)

//go:linkname F_TLSX_UseSupportedCurve github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_TLSX_UseSupportedCurve
func F_TLSX_UseSupportedCurve(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_TLSX_KeyShare_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_TLSX_KeyShare_Process
func F_TLSX_KeyShare_Process(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_GetSize github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_TLSX_GetSize
func F_TLSX_GetSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_TLSX_Write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_TLSX_Write
func F_TLSX_Write(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F_fgets github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fgets
func F_fgets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___secs_to_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___secs_to_tm
func F___secs_to_tm(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F___secs_to_zone github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___secs_to_zone
func F___secs_to_zone(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_wolfSSL_EVP_CipherInit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherInit
func F_wolfSSL_EVP_CipherInit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_EVP_CIPHER_CTX_free
func F_wolfSSL_EVP_CIPHER_CTX_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_RSA_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_free
func F_wolfSSL_RSA_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EC_KEY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_EC_KEY_free
func F_wolfSSL_EC_KEY_free(m *base.Module, l0 int32)

//go:linkname F_ec_point_external_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_external_set
func F_ec_point_external_set(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_RSA_To_Der_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_To_Der_ex
func F_wolfSSL_RSA_To_Der_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetDhExternal_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SetDhExternal_ex
func F_SetDhExternal_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_new_ex
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_evp_digest_pk_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_evp_digest_pk_init
func F_wolfSSL_evp_digest_pk_init(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CertManagerFree github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CertManagerFree
func F_wolfSSL_CertManagerFree(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_Init
func F_wolfSSL_Init(m *base.Module) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_CTX_free
func F_wolfSSL_CTX_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_CertManagerLoadCRLFile github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_CertManagerLoadCRLFile
func F_wolfSSL_CertManagerLoadCRLFile(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_RemoveCA github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_RemoveCA
func F_RemoveCA(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_free
func F_wolfSSL_X509_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_NAME_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_copy
func F_wolfSSL_X509_NAME_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_pop_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_sk_X509_NAME_pop_free
func F_wolfSSL_sk_X509_NAME_pop_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_BIO_new github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BIO_new
func F_wolfSSL_BIO_new(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_BIO_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_BIO_free
func F_wolfSSL_BIO_free(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_sk_X509_NAME_push github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_sk_X509_NAME_push
func F_wolfSSL_sk_X509_NAME_push(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_NAME_free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_X509_NAME_free
func F_wolfSSL_X509_NAME_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_STORE_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_free
func F_wolfSSL_X509_STORE_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_bn_radix2bn github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_bn_radix2bn
func F_wolfssl_bn_radix2bn(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ASN1_INTEGER_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_ASN1_INTEGER_free
func F_wolfSSL_ASN1_INTEGER_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_INTEGER_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ASN1_INTEGER_dup
func F_wolfSSL_ASN1_INTEGER_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_OBJECT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_OBJECT_free
func F_wolfSSL_ASN1_OBJECT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_OBJ_obj2nid github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_OBJ_obj2nid
func F_wolfSSL_OBJ_obj2nid(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_set github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_set
func F_wolfSSL_ASN1_STRING_set(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_d2i_ASN1_STRING github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_d2i_ASN1_STRING
func F_d2i_ASN1_STRING(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_TIME_diff github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_ASN1_TIME_diff
func F_wolfSSL_ASN1_TIME_diff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_RAND_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RAND_bytes
func F_wolfSSL_RAND_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_SetRsaExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SetRsaExternal
func F_SetRsaExternal(m *base.Module, l0 int32) int32

//go:linkname F_pem_read_bio_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pem_read_bio_key
func F_pem_read_bio_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfssl_ec_group_d2i github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_ec_group_d2i
func F_wolfssl_ec_group_d2i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_d2i_evp_pkey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_d2i_evp_pkey
func F_d2i_evp_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_sk_dup github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_sk_dup
func F_wolfSSL_sk_dup(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_sk_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_sk_insert
func F_wolfSSL_sk_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_write github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_write
func F_wolfSSL_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_CTX_use_PrivateKey_file github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_CTX_use_PrivateKey_file
func F_wolfSSL_CTX_use_PrivateKey_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_sk_X509_push github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_sk_X509_push
func F_wolfSSL_sk_X509_push(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfssl_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_set_tmp_dh
func F_wolfssl_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfssl_ctx_set_tmp_dh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_ctx_set_tmp_dh
func F_wolfssl_ctx_set_tmp_dh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_set_options github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_set_options
func F_wolfSSL_set_options(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_set_curves_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_set_curves_list
func F_set_curves_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BIO_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_BIO_reset
func F_wolfSSL_BIO_reset(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_get_ext_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_X509_get_ext_count
func F_wolfSSL_X509_get_ext_count(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_X509_EXTENSION_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_EXTENSION_free
func F_wolfSSL_X509_EXTENSION_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_dns_entry_othername_to_gn github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_dns_entry_othername_to_gn
func F_wolfssl_dns_entry_othername_to_gn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_loadX509orX509REQFromBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_loadX509orX509REQFromBuffer
func F_loadX509orX509REQFromBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_X509_STORE_add_cert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_X509_STORE_add_cert
func F_wolfSSL_X509_STORE_add_cert(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_i2d_X509_NAME github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_i2d_X509_NAME
func F_wolfSSL_i2d_X509_NAME(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_PEM_write_bio_X509 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_PEM_write_bio_X509
func F_wolfSSL_PEM_write_bio_X509(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_check_host github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_X509_check_host
func F_wolfSSL_X509_check_host(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfssl_conf_find_cmd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfssl_conf_find_cmd
func F_wolfssl_conf_find_cmd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_STORE_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wolfSSL_X509_STORE_CTX_free
func F_wolfSSL_X509_STORE_CTX_free(m *base.Module, l0 int32)

//go:linkname F_addAllButSelfSigned github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_addAllButSelfSigned
func F_addAllButSelfSigned(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_X509StoreVerifyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_X509StoreVerifyCert
func F_X509StoreVerifyCert(m *base.Module, l0 int32) int32

//go:linkname F_BuildTls13Message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildTls13Message
func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_AesSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AesSetKey
func F_wc_AesSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_AesSetKeyLocal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesSetKeyLocal
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_AesCbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_AesCbcEncrypt
func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesGcmEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AesGcmEncrypt
func F_wc_AesGcmEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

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

//go:linkname F_GetASNHeader_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetASNHeader_ex
func F_GetASNHeader_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DecodeRsaPssParams github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DecodeRsaPssParams
func F_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_CheckPrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_CheckPrivateKey
func F_wc_CheckPrivateKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_DecodeAsymKey_Assign github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeAsymKey_Assign
func F_DecodeAsymKey_Assign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_TraditionalEnc_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TraditionalEnc_ex
func F_TraditionalEnc_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_FreeSignatureCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeSignatureCtx
func F_FreeSignatureCtx(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Ed25519PublicKeyToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Ed25519PublicKeyToDer
func F_wc_Ed25519PublicKeyToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetName github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetName
func F_GetName(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_GetCertName github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_GetCertName
func F_GetCertName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_ExtractDate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ExtractDate
func F_ExtractDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ValidateDate github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ValidateDate
func F_wc_ValidateDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DecodeExtensionType github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_DecodeExtensionType
func F_DecodeExtensionType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ConfirmSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ConfirmSignature
func F_ConfirmSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_DecodePolicyOID github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DecodePolicyOID
func F_DecodePolicyOID(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCert github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseCert
func F_ParseCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_MakeSigner github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_MakeSigner
func F_MakeSigner(m *base.Module, l0 int32) int32

//go:linkname F_FreeSigner github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeSigner
func F_FreeSigner(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeSignerTable github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_FreeSignerTable
func F_FreeSignerTable(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_FreeSignerTableType github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_FreeSignerTableType
func F_FreeSignerTableType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_AllocDer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_AllocDer
func F_AllocDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_EncryptedInfoParse github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_EncryptedInfoParse
func F_wc_EncryptedInfoParse(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_SetNameEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetNameEx
func F_SetNameEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_AddSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_AddSignature
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_MakeCert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_MakeCert_ex
func F_wc_MakeCert_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_EncodeExtensions github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_EncodeExtensions
func F_EncodeExtensions(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetNameFromDcert github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_SetNameFromDcert
func F_SetNameFromDcert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_SetCert_LoadDer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_SetCert_LoadDer
func F_wc_SetCert_LoadDer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_VerifyCRL_Signature github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_VerifyCRL_Signature
func F_VerifyCRL_Signature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_DoBase64_Encode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_DoBase64_Encode
func F_DoBase64_Encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Des_SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des_SetKey
func F_wc_Des_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Des3_SetKey
func F_wc_Des3_SetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Des_CbcEncrypt
func F_wc_Des_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3_CbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Des3_CbcEncrypt
func F_wc_Des3_CbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_Des3Init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Des3Init
func F_wc_Des3Init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_pow github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pow
func F_pow(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F_log github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_log
func F_log(m *base.Module, l0 float64) float64

//go:linkname F__ecc_projective_add_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ecc_projective_add_point
func F__ecc_projective_add_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ecc_projective_dbl_point github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ecc_projective_dbl_point
func F__ecc_projective_dbl_point(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_gen_z github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_gen_z
func F_wc_ecc_gen_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ecc_new_point github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_new_point
func F_wc_ecc_new_point(m *base.Module) int32

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_shared_secret github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_shared_secret
func F_wc_ecc_shared_secret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_curve_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ecc_curve_free
func F_wc_ecc_curve_free(m *base.Module, l0 int32)

//go:linkname F_ecc_make_pub_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ecc_make_pub_ex
func F_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_get_oid github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ecc_get_oid
func F_wc_ecc_get_oid(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_sign_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ed25519_sign_msg_ex
func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_export_public github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_export_public
func F_wc_ed25519_export_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_only github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ed25519_import_private_only
func F_wc_ed25519_import_private_only(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_import_private_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ed25519_import_private_key
func F_wc_ed25519_import_private_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_fe_tobytes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_tobytes
func F_fe_tobytes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_invert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_fe_invert
func F_fe_invert(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fe_isnegative github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fe_isnegative
func F_fe_isnegative(m *base.Module, l0 int32) int32

//go:linkname F_ge_scalarmult_base github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ge_scalarmult_base
func F_ge_scalarmult_base(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F_wc_ClearErrorNodes github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_ClearErrorNodes
func F_wc_ClearErrorNodes(m *base.Module)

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

//go:linkname F_wc_Md5Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Copy
func F_wc_Md5Copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_create_mac github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_PKCS12_create_mac
func F_wc_PKCS12_create_mac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_PBKDF1 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_PBKDF1
func F_wc_PBKDF1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_PBKDF2_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_PBKDF2_ex
func F_wc_PBKDF2_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_PKCS12_PBKDF_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_PKCS12_PBKDF_ex
func F_wc_PKCS12_PBKDF_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_Hash_df github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Hash_df
func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__InitRng
func F__InitRng(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_rng_free github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_rng_free
func F_wc_rng_free(m *base.Module, l0 int32)

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_FreeRsaKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_FreeRsaKey
func F_wc_FreeRsaKey(m *base.Module, l0 int32) int32

//go:linkname F_RsaPrivateDecryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_RsaPrivateDecryptEx
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F__CheckProbablePrime github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__CheckProbablePrime
func F__CheckProbablePrime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_InitSha_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha_ex
func F_wc_InitSha_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ShaUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_ShaUpdate
func F_wc_ShaUpdate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Transform_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_Transform_2
func F_Transform_2(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_ShaFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ShaFinal
func F_wc_ShaFinal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_InitSha
func F_wc_InitSha(m *base.Module, l0 int32) int32

//go:linkname F_wc_ShaCopy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ShaCopy
func F_wc_ShaCopy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha256Update github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha256Update
func F_wc_Sha256Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Transform_Sha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_Transform_Sha256
func F_Transform_Sha256(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_Sha256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha256Final
func F_wc_Sha256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha224_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha224_ex
func F_wc_InitSha224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha224Final
func F_wc_Sha224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_Sha224Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_Sha224Copy
func F_wc_Sha224Copy(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_wc_Sha384Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha384Final
func F_wc_Sha384Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_InitSha384_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitSha384_ex
func F_wc_InitSha384_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha512Copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_Sha512Copy
func F_wc_Sha512Copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Final github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_Sha512_224Final
func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Sha512_224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Sha512_224Free
func F_wc_Sha512_224Free(m *base.Module, l0 int32)

//go:linkname F_wc_Sha512_256Final github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Sha512_256Final
func F_wc_Sha512_256Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RefWithMutexInc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RefWithMutexInc
func F_wolfSSL_RefWithMutexInc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_UnLockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_UnLockMutex
func F_wc_UnLockMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_CryptKey github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_wc_CryptKey
func F_wc_CryptKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mp_rand github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mp_rand
func F_mp_rand(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_init
func F_sp_init(m *base.Module, l0 int32) int32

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

//go:linkname F__sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__sp_mod
func F__sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__sp_div github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__sp_div
func F__sp_div(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_mont_norm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_mont_norm
func F_sp_mont_norm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_read_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_unsigned_bin
func F_sp_read_unsigned_bin(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_to_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_to_unsigned_bin
func F_sp_to_unsigned_bin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_read_radix github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_read_radix
func F_sp_read_radix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_todecimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_todecimal
func F_sp_todecimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_gcd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_gcd
func F_sp_gcd(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_3072_mont_reduce_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_mont_reduce_112
func F_sp_3072_mont_reduce_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_sp_3072_add_56
func F_sp_3072_add_56(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_sqr_56 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sqr_56
func F_sp_3072_sqr_56(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_3072_sub_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_3072_sub_112
func F_sp_3072_sub_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_add_112 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_3072_add_112
func F_sp_3072_add_112(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_3072_norm_224 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_3072_norm_224
func F_sp_3072_norm_224(m *base.Module, l0 int32)

//go:linkname F_sp_4096_sqr_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_4096_sqr_162
func F_sp_4096_sqr_162(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_4096_mod_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mod_162
func F_sp_4096_mod_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mul_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_4096_mul_162
func F_sp_4096_mul_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mont_reduce_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mont_reduce_162
func F_sp_4096_mont_reduce_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_sub_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sub_162
func F_sp_4096_sub_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mysql_real_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mysql_real_connect
func F_mysql_real_connect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F___funcs_on_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___funcs_on_exit
func F___funcs_on_exit(m *base.Module)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_bitmap_init
func F_my_bitmap_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_bitmap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_bitmap_free
func F_my_bitmap_free(m *base.Module, l0 int32)

//go:linkname F_read_4_hexdigits github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_read_4_hexdigits
func F_read_4_hexdigits(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_read_keyname_chr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_read_keyname_chr
func F_json_read_keyname_chr(m *base.Module, l0 int32) int32

//go:linkname F_json_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_read_value
func F_json_read_value(m *base.Module, l0 int32) int32

//go:linkname F_json_scan_next github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_scan_next
func F_json_scan_next(m *base.Module, l0 int32) int32

//go:linkname F_json_skip_key github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_skip_key
func F_json_skip_key(m *base.Module, l0 int32) int32

//go:linkname F_json_unescape github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_unescape
func F_json_unescape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_escape
func F_json_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_smart_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_smart_read_value
func F_smart_read_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_my_load_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_load_defaults
func F_my_load_defaults(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_free_defaults github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_free_defaults
func F_free_defaults(m *base.Module, l0 int32)

//go:linkname F_getopt_ll_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getopt_ll_limit_value
func F_getopt_ll_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_getopt_ull_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_getopt_ull_limit_value
func F_getopt_ull_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F_get_bool_argument github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_get_bool_argument
func F_get_bool_argument(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getopt_ull github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getopt_ull
func F_getopt_ull(m *base.Module, l0 int32, l1 int32, l2 int32) int64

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

//go:linkname F_list_add github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_add
func F_list_add(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_list_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_delete
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_unreg_request_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_unreg_request_1
func F_unreg_request_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_unlink_hash_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_unlink_hash_1
func F_unlink_hash_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_repartition_key_cache_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_repartition_key_cache_internal
func F_repartition_key_cache_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_key_cache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_key_cache_read
func F_key_cache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__mi_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_write_keypage
func F__mi_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__mi_dispose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_dispose
func F__mi_dispose(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__mi_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_new
func F__mi_new(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__mi_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_check_index
func F__mi_check_index(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__mi_put_key_in_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_put_key_in_record
func F__mi_put_key_in_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_check_index_tuple_real github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_check_index_tuple_real
func F_mi_check_index_tuple_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_unique_comp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_unique_comp
func F_mi_unique_comp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_dynmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_dynmap_file
func F_mi_dynmap_file(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_write_dynamic_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_write_dynamic_record_1
func F_write_dynamic_record_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__mi_calc_blob_length github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_calc_blob_length
func F__mi_calc_blob_length(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mi_log github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_log
func F_mi_log(m *base.Module, l0 int32)

//go:linkname F__myisam_log_command github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__myisam_log_command
func F__myisam_log_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__mi_find_half_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_find_half_pos
func F__mi_find_half_pos(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_ck_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_ck_real_delete
func F__mi_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_remove_key_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_remove_key_1
func F_remove_key_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_ft_del
func F__mi_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_ft_free_stopwords github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_ft_free_stopwords
func F_ft_free_stopwords(m *base.Module)

//go:linkname F_my_msync github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_msync
func F_my_msync(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_lock_database
func F_mi_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_test_if_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__mi_test_if_changed
func F__mi_test_if_changed(m *base.Module, l0 int32) int32

//go:linkname F__mi_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__mi_mark_file_changed
func F__mi_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F__mi_decrement_open_count github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_decrement_open_count
func F__mi_decrement_open_count(m *base.Module, l0 int32)

//go:linkname F_thr_lock_info_init github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thr_lock_info_init
func F_thr_lock_info_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rtree_get_req github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rtree_get_req
func F_rtree_get_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_rtree_insert_level github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_rtree_insert_level
func F_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_rtree_delete_req github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_rtree_delete_req
func F_rtree_delete_req(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_read_static_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_read_static_record
func F__mi_read_static_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F_mi_alloc_rec_buff github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_alloc_rec_buff
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_open_datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_open_datafile
func F_mi_open_datafile(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_state_info_write
func F_mi_state_info_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_read_dsk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_state_info_read_dsk
func F_mi_state_info_read_dsk(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_close github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_mi_close
func F_mi_close(m *base.Module, l0 int32) int32

//go:linkname F_mi_rkey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rkey
func F_mi_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mi_yield_and_check_if_killed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mi_yield_and_check_if_killed
func F_mi_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_redel github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_redel
func F_my_redel(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_my_create_backup_name github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_create_backup_name
func F_my_create_backup_name(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_my_b_gets github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_b_gets
func F_my_b_gets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fn_same github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_fn_same
func F_fn_same(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_handler_delete_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_handler_delete_with_symlink
func F_my_handler_delete_with_symlink(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_chk_index_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_chk_index_1
func F_chk_index_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_sort_get_next_record_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_get_next_record_1
func F_sort_get_next_record_1(m *base.Module, l0 int32) int32

//go:linkname F_sort_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sort_write_record
func F_sort_write_record(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__222__throw_overflow_errorB8ne200100EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__222__throw_overflow_errorB8ne200100EPKc
func F__ZNSt3__222__throw_overflow_errorB8ne200100EPKc(m *base.Module)

//go:linkname F_killed_ptr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_killed_ptr
func F_killed_ptr(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mi_check_print_warning github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mi_check_print_warning
func F_mi_check_print_warning(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__mi_report_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__mi_report_crashed
func F__mi_report_crashed(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F_lf_hash_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_lf_hash_iterate
func F_lf_hash_iterate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_lf_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_lf_hash_search
func F_lf_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_ft_linearize github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_ft_linearize
func F_maria_ft_linearize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_initializer
func F_maria_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_trnman_init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_trnman_init
func F_trnman_init(m *base.Module, l0 int64) int32

//go:linkname F_trnman_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_trnman_destroy
func F_trnman_destroy(m *base.Module)

//go:linkname F_trnman_new_trn github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_trnman_new_trn
func F_trnman_new_trn(m *base.Module, l0 int32) int32

//go:linkname F_trnman_end_trn github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_trnman_end_trn
func F_trnman_end_trn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_trnman_can_read_from github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_trnman_can_read_from
func F_trnman_can_read_from(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_init_pagecache github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_init_pagecache
func F_init_pagecache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_end_pagecache github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_end_pagecache
func F_end_pagecache(m *base.Module, l0 int32, l1 int32)

//go:linkname F_pagecache_unlock_by_link github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pagecache_unlock_by_link
func F_pagecache_unlock_by_link(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F_pagecache_read github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pagecache_read
func F_pagecache_read(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_pagecache_write_part github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_pagecache_write_part
func F_pagecache_write_part(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32

//go:linkname F_flush_pagecache_blocks_with_filter github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_flush_pagecache_blocks_with_filter
func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ma_pack_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_pack_get_block_info
func F__ma_pack_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32

//go:linkname F__ma_setup_live_state github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_setup_live_state
func F__ma_setup_live_state(m *base.Module, l0 int32) int32

//go:linkname F__ma_reset_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_reset_state
func F__ma_reset_state(m *base.Module, l0 int32)

//go:linkname F__ma_remove_table_from_trnman github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_remove_table_from_trnman
func F__ma_remove_table_from_trnman(m *base.Module, l0 int32)

//go:linkname F_rand github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_rand
func F_rand(m *base.Module) int32

//go:linkname F_my_rnd_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_rnd_init
func F_my_rnd_init(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_rnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_rnd
func F_my_rnd(m *base.Module, l0 int32) float64

//go:linkname F_ma_control_file_write_and_force github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_control_file_write_and_force
func F_ma_control_file_write_and_force(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_tprint github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_tprint
func F_tprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ma_redo_not_needed_for_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_redo_not_needed_for_page
func F__ma_redo_not_needed_for_page(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32

//go:linkname F__ma_bitmap_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_flush
func F__ma_bitmap_flush(m *base.Module, l0 int32) int32

//go:linkname F__ma_bitmap_get_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_bitmap_get_page_bits
func F__ma_bitmap_get_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ma_bitmap_reset_full_page_bits github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_reset_full_page_bits
func F__ma_bitmap_reset_full_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_bitmap_set github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_set
func F__ma_bitmap_set(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_write_keypage
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_new
func F__ma_new(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ma_compact_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_compact_keypage
func F__ma_compact_keypage(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ma_search github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ma_search
func F__ma_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_search_no_save github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_search_no_save
func F__ma_search_no_save(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_kpointer
func F__ma_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_get_last_key
func F__ma_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_ck_real_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_ck_real_delete
func F__ma_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_ft_parse
func F__ma_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_ft_erase github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_ft_erase
func F__ma_ft_erase(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ck_real_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_ck_real_write_btree
func F__ma_ck_real_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_insert
func F__ma_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ma_log_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_log_new
func F__ma_log_new(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_rtree_add_key github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_maria_rtree_add_key
func F_maria_rtree_add_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_set_key_mbr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rtree_set_key_mbr
func F_maria_rtree_set_key_mbr(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_maria_rtree_find_first github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_rtree_find_first
func F_maria_rtree_find_first(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_rtree_insert_req github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rtree_insert_req
func F_maria_rtree_insert_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_maria_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_delete_all_rows
func F_maria_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_extend_area_on_page github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_extend_area_on_page
func F_extend_area_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_extend_directory github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_extend_directory
func F_extend_directory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_translog_walk_filenames github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_translog_walk_filenames
func F_translog_walk_filenames(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_get_last_page_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_get_last_page_addr
func F_translog_get_last_page_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_first_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_translog_first_file
func F_translog_first_file(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_translog_get_page github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_get_page
func F_translog_get_page(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_translog_create_new_file github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_translog_create_new_file
func F_translog_create_new_file(m *base.Module) int32

//go:linkname F_translog_scanner_init github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_scanner_init
func F_translog_scanner_init(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_get_next_chunk github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_get_next_chunk
func F_translog_get_next_chunk(m *base.Module, l0 int32) int32

//go:linkname F_translog_read_record_header github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_read_record_header
func F_translog_read_record_header(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_translog_truncate_log github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_translog_truncate_log
func F_translog_truncate_log(m *base.Module, l0 int64) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_free_record_header github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_free_record_header
func F_translog_free_record_header(m *base.Module, l0 int32)

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_translog_read_next_record_header github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_translog_read_next_record_header
func F_translog_read_next_record_header(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_translog_next_LSN github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_translog_next_LSN
func F_translog_next_LSN(m *base.Module, l0 int64, l1 int64) int64

//go:linkname F_maria_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_lock_database
func F_maria_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_ma_crypt_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ma_crypt_free
func F_ma_crypt_free(m *base.Module, l0 int32)

//go:linkname F_pselect github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_pselect
func F_pselect(m *base.Module, l0 int32) int32

//go:linkname F_maria_open github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_open
func F_maria_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_state_info_write
func F__ma_state_info_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_dynmap_file github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_dynmap_file
func F__ma_dynmap_file(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ma_read_dynamic_record github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_read_dynamic_record
func F__ma_read_dynamic_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_transid_get_packed github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_transid_get_packed
func F_transid_get_packed(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_sync_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_sync_table_files
func F__ma_sync_table_files(m *base.Module, l0 int32) int32

//go:linkname F_maria_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_reset
func F_maria_reset(m *base.Module, l0 int32) int32

//go:linkname F__ma_set_fatal_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_set_fatal_error
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_set_fatal_error_with_share github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_set_fatal_error_with_share
func F__ma_set_fatal_error_with_share(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_update_tmp_file_size github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_update_tmp_file_size
func F__ma_update_tmp_file_size(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F_really_execute_checkpoint github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_really_execute_checkpoint
func F_really_execute_checkpoint(m *base.Module) int32

//go:linkname F_ma_checkpoint_init github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_checkpoint_init
func F_ma_checkpoint_init(m *base.Module, l0 int32) int32

//go:linkname F_ma_checkpoint_end github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ma_checkpoint_end
func F_ma_checkpoint_end(m *base.Module)

//go:linkname F_new_table github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_new_table
func F_new_table(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F_close_all_tables github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_close_all_tables
func F_close_all_tables(m *base.Module, l0 int32) int32

//go:linkname F__ma_tmp_disable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_tmp_disable_logging_for_table
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ma_reenable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_reenable_logging_for_table
func F__ma_reenable_logging_for_table(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_print_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_print_key
func F__ma_print_key(m *base.Module, l0 int32, l1 int32)

//go:linkname F_protect_against_repair_crash github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_protect_against_repair_crash
func F_protect_against_repair_crash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_update_state_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_maria_update_state_info
func F_maria_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ma_commit github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ma_commit
func F_ma_commit(m *base.Module, l0 int32) int32

//go:linkname F_maria_panic github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_maria_panic
func F_maria_panic(m *base.Module, l0 int32) int32

//go:linkname F__ma_report_progress github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_report_progress
func F__ma_report_progress(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8ha_maria4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8ha_maria4infoEj
func F__ZN8ha_maria4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8ha_maria14enable_indexesE6BitmapILj64EEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8ha_maria14enable_indexesE6BitmapILj64EEb
func F__ZN8ha_maria14enable_indexesE6BitmapILj64EEb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPsLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPsLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPsLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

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

//go:linkname F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_
func F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19is_secure_file_pathPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19is_secure_file_pathPc
func F__Z19is_secure_file_pathPc(m *base.Module, l0 int32) int32

//go:linkname F__Z14next_thread_idv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14next_thread_idv
func F__Z14next_thread_idv(m *base.Module) int64

//go:linkname F__ZN8Protocol5writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Protocol5writeEv
func F__ZN8Protocol5writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__225__throw_bad_function_callB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__225__throw_bad_function_callB8ne200100Ev
func F__ZNSt3__225__throw_bad_function_callB8ne200100Ev(m *base.Module)

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F___lookup_serv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F___lookup_serv
func F___lookup_serv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_poll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_poll
func F_poll(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_setsockopt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_setsockopt
func F_setsockopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F___lookup_ipliteral github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___lookup_ipliteral
func F___lookup_ipliteral(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___fclose_ca github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___fclose_ca
func F___fclose_ca(m *base.Module, l0 int32)

//go:linkname F_handle_ssl_io_error github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_handle_ssl_io_error
func F_handle_ssl_io_error(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sslconnect github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_sslconnect
func F_sslconnect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_vio_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_vio_timeout
func F_vio_timeout(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_vio_new github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_vio_new
func F_vio_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_mysql_server_end github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_server_end
func F_mysql_server_end(m *base.Module)

//go:linkname F_mysql_query github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mysql_query
func F_mysql_query(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getsockname github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_getsockname
func F_getsockname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mbsrtowcs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mbsrtowcs
func F_mbsrtowcs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_new_VioSSLConnectorFd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_new_VioSSLConnectorFd
func F_new_VioSSLConnectorFd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_cli_safe_read_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_cli_safe_read_reallen
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mysql_close github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mysql_close
func F_mysql_close(m *base.Module, l0 int32)

//go:linkname F_mysql_free_result github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_free_result
func F_mysql_free_result(m *base.Module, l0 int32)

//go:linkname F_mysql_init github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mysql_init
func F_mysql_init(m *base.Module, l0 int32) int32

//go:linkname F_mysql_store_result github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_store_result
func F_mysql_store_result(m *base.Module, l0 int32) int32

//go:linkname F_mysql_fetch_row github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_fetch_row
func F_mysql_fetch_row(m *base.Module, l0 int32) int32

//go:linkname F__Z10read_textsPKcS0_PPPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z10read_textsPKcS0_PPPS0_
func F__Z10read_textsPKcS0_PPPS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_bin2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_bin2decimal
func F_bin2decimal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK5Field11set_warningEji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field11set_warningEji
func F__ZNK5Field11set_warningEji(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi
func F__ZN10Field_real10get_doubleEPKcmPK15charset_info_stPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) float64

//go:linkname F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field15make_send_fieldEP10Send_field
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8Temporal9Warn_pushD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Temporal9Warn_pushD2Ev
func F__ZN8Temporal9Warn_pushD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Field_row17row_create_fieldsEP3THDP4ListI16Spvar_definitionE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Field_row17row_create_fieldsEP3THDP4ListI16Spvar_definitionE
func F__ZN9Field_row17row_create_fieldsEP3THDP4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Field_decimal5storeEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Field_decimal5storeEPKcmPK15charset_info_st
func F__ZN13Field_decimal5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Field_float5storeEd github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Field_float5storeEd
func F__ZN11Field_float5storeEd(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb
func F__ZN12Value_source28Converter_double_to_longlong12push_warningEP3THDdb(m *base.Module, l0 int32, l1 float64, l2 int32)

//go:linkname F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci
func F__ZNK5Field20set_datetime_warningEN21Sql_state_errno_level18enum_warning_levelEjPK7ErrConvPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc
func F__ZN14Field_temporal36store_TIME_return_code_with_warningsEiPK7ErrConvPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDPid11date_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8DatetimeC2EP3THDPid11date_mode_tj
func F__ZN8DatetimeC2EP3THDPid11date_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32

//go:linkname F__ZN8DatetimeC2EP3THDPiPK10my_decimal11date_mode_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8DatetimeC2EP3THDPiPK10my_decimal11date_mode_tj
func F__ZN8DatetimeC2EP3THDPiPK10my_decimal11date_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN15Field_varstring5storeEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15Field_varstring5storeEPKcmPK15charset_info_st
func F__ZN15Field_varstring5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Field_bit5storeEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Field_bit5storeEPKcmPK15charset_info_st
func F__ZN9Field_bit5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK17Column_definition12check_lengthEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK17Column_definition12check_lengthEjj
func F__ZNK17Column_definition12check_lengthEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Column_definition33fix_attributes_temporal_with_timeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition33fix_attributes_temporal_with_timeEj
func F__ZN17Column_definition33fix_attributes_temporal_with_timeEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definitionC2EP3THDP5FieldS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definitionC2EP3THDP5FieldS3_
func F__ZN17Column_definitionC2EP3THDP5FieldS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility
func F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5Field26save_in_field_ignore_valueEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5Field26save_in_field_ignore_valueEb
func F__ZN5Field26save_in_field_ignore_valueEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string
func F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17set_field_to_nullP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z17set_field_to_nullP5Field
func F__Z17set_field_to_nullP5Field(m *base.Module, l0 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Copy_field3setEP5FieldS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Copy_field3setEP5FieldS1_b
func F__ZN10Copy_field3setEP5FieldS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_deflate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_deflate
func F_deflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateInit2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_inflateInit2_
func F_inflateInit2_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateInit_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_inflateInit_
func F_inflateInit_(m *base.Module, l0 int32) int32

//go:linkname F_inflate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_inflate
func F_inflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_inflateEnd
func F_inflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy
func F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache
func F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i
func F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN9SORT_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9SORT_INFOD2Ev
func F__ZN9SORT_INFOD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Filesort7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Filesort7cleanupEv
func F__ZN8Filesort7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb
func F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL10my_b_writeP11st_io_cachePKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10my_b_writeP11st_io_cachePKhm
func F__ZL10my_b_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition13del_ren_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition13del_ren_tableEPKcS1_
func F__ZN12ha_partition13del_ren_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z
func F__Z15print_admin_msgP3THDjbPKcR6StringPK25st_mysql_const_lex_stringS2_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN12ha_partition21prepare_new_partitionEP5TABLEP14HA_CREATE_INFOP7handlerPKcP17partition_element github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition21prepare_new_partitionEP5TABLEP14HA_CREATE_INFOP7handlerPKcP17partition_element
func F__ZN12ha_partition21prepare_new_partitionEP5TABLEP14HA_CREATE_INFOP7handlerPKcP17partition_element(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN12ha_partition21cleanup_new_partitionEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition21cleanup_new_partitionEj
func F__ZN12ha_partition21cleanup_new_partitionEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ha_partition24calculate_key_hash_valueEPP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition24calculate_key_hash_valueEPP5Field
func F__ZN12ha_partition24calculate_key_hash_valueEPP5Field(m *base.Module, l0 int32) int64

//go:linkname F__Z9writefilePKcS0_S0_bPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9writefilePKcS0_S0_bPKhm
func F__Z9writefilePKcS0_S0_bPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wild_compare github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wild_compare
func F_wild_compare(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19ha_close_connectionP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19ha_close_connectionP3THD
func F__Z19ha_close_connectionP3THD(m *base.Module, l0 int32)

//go:linkname F__Z13ha_end_backupv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ha_end_backupv
func F__Z13ha_end_backupv(m *base.Module)

//go:linkname F__Z17ha_rollback_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17ha_rollback_transP3THDb
func F__Z17ha_rollback_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15ha_commit_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15ha_commit_transP3THDb
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb
func F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28ha_commit_or_rollback_by_xidP5xid_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28ha_commit_or_rollback_by_xidP5xid_tb
func F__Z28ha_commit_or_rollback_by_xidP5xid_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10ha_recoverP7st_hashP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z10ha_recoverP7st_hashP11st_mem_root
func F__Z10ha_recoverP7st_hashP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20ha_release_savepointP3THDP12st_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20ha_release_savepointP3THDP12st_savepoint
func F__Z20ha_release_savepointP3THDP12st_savepoint(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN7handler13ha_index_initEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler13ha_index_initEjb
func F__ZN7handler13ha_index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function
func F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F__ZN7handler25ha_release_auto_incrementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler25ha_release_auto_incrementEv
func F__ZN7handler25ha_release_auto_incrementEv(m *base.Module, l0 int32)

//go:linkname F__Z18print_keydup_errorP5TABLEP6st_keyPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18print_keydup_errorP5TABLEP6st_keyPKcm
func F__Z18print_keydup_errorP5TABLEP6st_keyPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13Binary_string10c_ptr_safeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string10c_ptr_safeEv
func F__ZN13Binary_string10c_ptr_safeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Binary_string5c_ptrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string5c_ptrEv
func F__ZN13Binary_string5c_ptrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11get_dup_keyEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler11get_dup_keyEi
func F__ZN7handler11get_dup_keyEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt
func F__ZN7handler20ha_check_for_upgradeEP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_end_bulk_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler18ha_end_bulk_insertEv
func F__ZN7handler18ha_end_bulk_insertEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info
func F__ZN7handler30ha_prepare_inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK18Alter_inplace_info24report_unsupported_errorEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK18Alter_inplace_info24report_unsupported_errorEPKcS1_
func F__ZNK18Alter_inplace_info24report_unsupported_errorEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb
func F__Z15ha_create_tableP3THDPKcS2_S2_P14HA_CREATE_INFOP34st_mysql_const_unsigned_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb
func F__Z15ha_table_existsP3THDPK25st_mysql_const_lex_stringS3_P34st_mysql_const_unsigned_lex_stringPP10handlertonPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14ha_show_statusP3THDP10handlerton12ha_stat_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14ha_show_statusP3THDP10handlerton12ha_stat_type
func F__Z14ha_show_statusP3THDP10handlerton12ha_stat_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler23prepare_for_row_loggingEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler23prepare_for_row_loggingEv
func F__ZN7handler23prepare_for_row_loggingEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18prepare_for_modifyEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18prepare_for_modifyEbb
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler12ha_write_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler12ha_write_rowEPKh
func F__ZN7handler12ha_write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_delete_rowEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler13ha_delete_rowEPKh
func F__ZN7handler13ha_delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi
func F__ZN15Vers_parse_info16create_sys_fieldEP3THDRK16Lex_ident_columnP10Alter_infoi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK15Vers_parse_info16check_sys_fieldsERK15Lex_ident_tableRK12Lex_ident_dbP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK15Vers_parse_info16check_sys_fieldsERK15Lex_ident_tableRK12Lex_ident_dbP10Alter_info
func F__ZNK15Vers_parse_info16check_sys_fieldsERK15Lex_ident_tableRK12Lex_ident_dbP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db
func F__ZNK15Vers_parse_info16check_conditionsERK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db
func F__ZN34Table_scope_and_contents_source_st12check_fieldsEP3THDP10Alter_infoRK15Lex_ident_tableRK12Lex_ident_db(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15inc_host_errorsPKcP11Host_errors github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15inc_host_errorsPKcP11Host_errors
func F__Z15inc_host_errorsPKcP11Host_errors(m *base.Module, l0 int32, l1 int32)

//go:linkname F__pcre2_strncmp_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__pcre2_strncmp_8
func F__pcre2_strncmp_8(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_init_dynamic_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_init_dynamic_string
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_dynstr_append github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_dynstr_append
func F_dynstr_append(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_dynstr_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynstr_free
func F_dynstr_free(m *base.Module, l0 int32)

//go:linkname F__ZN14Arg_comparatorD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Arg_comparatorD2Ev
func F__ZN14Arg_comparatorD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN11in_longlongC2EP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11in_longlongC2EP3THDj
func F__ZN11in_longlongC2EP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj
func F__ZN12Item_func_in41fix_for_scalar_comparison_using_cmp_itemsEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12Item_func_in13fix_in_vectorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_func_in13fix_in_vectorEv
func F__ZN12Item_func_in13fix_in_vectorEv(m *base.Module, l0 int32)

//go:linkname F__ZN12cmp_item_row19prepare_comparatorsEP3THDRK25st_mysql_const_lex_stringPK9Item_argsj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12cmp_item_row19prepare_comparatorsEP3THDRK25st_mysql_const_lex_stringPK9Item_argsj
func F__ZN12cmp_item_row19prepare_comparatorsEP3THDRK25st_mysql_const_lex_stringPK9Item_argsj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Item_condC2EP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_condC2EP3THDP4ItemS3_
func F__ZN9Item_condC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21Regexp_processor_pcre7cleanupEv
func F__ZN21Regexp_processor_pcre7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEP4Itemij github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Regexp_processor_pcre4execEP4Itemij
func F__ZN21Regexp_processor_pcre4execEP4Itemij(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_equal12update_constEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_equal12update_constEP3THD
func F__ZN10Item_equal12update_constEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b
func F__ZN10Item_equal26create_pushable_equalitiesEP3THDP4ListI4ItemEMS3_FbPhES6_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item7val_strEP6StringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item7val_strEP6StringS1_PK15charset_info_st
func F__ZN4Item7val_strEP6StringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_boolERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_dateERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_textERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine
func F__ZN4Item23const_charset_converterEP3THDPK15charset_info_stbRK17Lex_ident_routine(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4Item19locale_from_val_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item19locale_from_val_strEv
func F__ZN4Item19locale_from_val_strEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4Item25save_in_field_no_warningsEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4Item25save_in_field_no_warningsEP5Fieldb
func F__ZN4Item25save_in_field_no_warningsEP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25mark_unsupported_functionPKcS0_Pvj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mark_unsupported_functionPKcS0_Pvj
func F__Z25mark_unsupported_functionPKcS0_Pvj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b
func F__ZN8Item_refC2EP3THDP23Name_resolution_contextPP4ItemRK25st_mysql_const_lex_stringS9_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji
func F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table
func F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field11val_decimalEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_field11val_decimalEP10my_decimal
func F__ZN10Item_field11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_field10val_resultEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_field10val_resultEv
func F__ZN10Item_field10val_resultEv(m *base.Module, l0 int32) float64

//go:linkname F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param11sync_clonesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_param11sync_clonesEv
func F__ZN10Item_param11sync_clonesEv(m *base.Module, l0 int32)

//go:linkname F__ZN10Item_param12set_longdataEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_param12set_longdataEPKcm
func F__ZN10Item_param12set_longdataEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Item_param5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_param5resetEv
func F__ZN10Item_param5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZL18make_default_fieldP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18make_default_fieldP3THDP5Field
func F__ZL18make_default_fieldP3THDP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes
func F__ZN10Item_param6PValue7val_strEP6StringPK19Type_std_attributes(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_param17convert_str_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_param17convert_str_valueEP3THD
func F__ZN10Item_param17convert_str_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root
func F__ZN4ListI10Item_fieldE9push_backEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item15eq_by_collationEPS_bPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item15eq_by_collationEPS_bPK15charset_info_st
func F__ZN4Item15eq_by_collationEPS_bPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field13save_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_field13save_in_fieldEP5Fieldb
func F__ZN10Item_field13save_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4Item17save_str_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item17save_str_in_fieldEP5Fieldb
func F__ZN4Item17save_str_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_field4sendEP8ProtocolP8st_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field4sendEP8ProtocolP8st_value
func F__ZN10Item_field4sendEP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_condC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_condC2EP3THD
func F__ZN9Item_condC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST
func F__ZN10Item_ident22ora_join_add_table_refEP24ora_join_processor_paramP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler
func F__ZN19Item_cache_temporalC2EP3THDPK12Type_handler(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string
func F__ZNK21Native_functions_hash4findEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func36check_argument_types_can_return_textEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func36check_argument_types_can_return_textEjj
func F__ZNK9Item_func36check_argument_types_can_return_textEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_strEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK9Item_func35check_argument_types_can_return_strEjj
func F__ZNK9Item_func35check_argument_types_can_return_strEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func15quick_fix_fieldEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func15quick_fix_fieldEv
func F__ZN9Item_func15quick_fix_fieldEv(m *base.Module, l0 int32)

//go:linkname F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE
func F__ZN9Item_func13traverse_condEPFvPK4ItemPvES3_NS0_14traverse_orderE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL
func F__ZN9Item_args22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type
func F__ZNK9Item_func10print_argsEP6Stringj15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb
func F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK14user_var_entry7val_strEPbP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK14user_var_entry7val_strEPbP6Stringj
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__Z19fix_rownum_pointersP3THDP13st_select_lexPy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19fix_rownum_pointersP3THDP13st_select_lexPy
func F__Z19fix_rownum_pointersP3THDP13st_select_lexPy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20Item_func_convexhullD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20Item_func_convexhullD2Ev
func F__ZN20Item_func_convexhullD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Item_func_simplifyD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Item_func_simplifyD2Ev
func F__ZN18Item_func_simplifyD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE
func F__ZN29Item_func_spatial_precise_relC2EP3THDP4ItemS3_N9Item_func8FunctypeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE
func F__ZN27Item_func_spatial_operationC2EP3THDP4ItemS3_N14Gcalc_function7op_typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

//go:linkname F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE
func F__ZNSt3__28ios_base16__call_callbacksENS0_5eventE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base7copyfmtERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__28ios_base7copyfmtERKS0_
func F__ZNSt3__28ios_base7copyfmtERKS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__28ios_base4swapERS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base4swapERS0_
func F__ZNSt3__28ios_base4swapERS0_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F_casemap github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_casemap
func F_casemap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc
func F__ZNSt3__29__num_getIcE17__stage2_int_prepERNS_8ios_baseERc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji
func F__ZNSt3__225__num_get_signed_integralB8ne200100IxEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji
func F__ZNSt3__227__num_get_unsigned_integralB8ne200100ItEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj
func F__ZNSt3__215__num_get_floatB8ne200100IeEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_
func F__ZNSt3__29__num_getIwE19__stage2_float_prepERNS_8ios_baseEPwRwS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw
func F__ZNSt3__29__num_getIwE19__stage2_float_loopEwRbRcPcRS4_wwRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjPw(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz
func F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100ImEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100ImEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100ImEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm
func F__ZNSt3__26locale5__impC2ERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIwLb0EE4initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__217moneypunct_bynameIwLb0EE4initEPKc
func F__ZNSt3__217moneypunct_bynameIwLb0EE4initEPKc(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__212ctype_bynameIcEC2EPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212ctype_bynameIcEC2EPKcm
func F__ZNSt3__212ctype_bynameIcEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEC2B8ne200100ILi0EEEPKw(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct
func F__ZNSt3__2L30checked_string_to_char_convertERcPKcP15__locale_struct(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__222__libcpp_unique_localeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__222__libcpp_unique_localeD2Ev
func F__ZNSt3__222__libcpp_unique_localeD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210__time_getC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__210__time_getC2EPKc
func F__ZNSt3__210__time_getC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE
func F__ZNSt3__218__time_get_storageIcE4initERKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212ctype_bynameIcED1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212ctype_bynameIcED1Ev
func F__ZNSt3__212ctype_bynameIcED1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE5eraseB8ne200100ENS_11__wrap_iterIPKwEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F_uncompress github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_uncompress
func F_uncompress(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Item_str_func11val_decimalEP10my_decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Item_str_func11val_decimalEP10my_decimal
func F__ZN13Item_str_func11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String
func F__ZN15Item_dyncol_get13get_dyn_valueEP3THDP23st_dynamic_column_valueP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE
func F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_
func F__ZN3fmt3v126detail19handle_dynamic_specINS0_7contextEEEvNS0_11arg_id_kindERiRKNS1_7arg_refINT_9char_typeEEERS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3fmt3v1212report_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v1212report_errorEPKc
func F__ZN3fmt3v1212report_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEiTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEiTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEiTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEjTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEjTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEjTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEExTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEExTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEExTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEoTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEoTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEoTnNSt3__29enable_ifIXaaaasr11is_integralIT1_EE5valuentsr3std7is_sameIS7_bEE5valuentsr3std7is_sameIS7_T_EE5valueEiE4typeELi0EEET0_SB_S7_(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEbTnNSt3__29enable_ifIXsr3std7is_sameIT1_bEE5valueEiE4typeELi0EEET0_SA_S7_RKNS0_12format_specsENS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEbTnNSt3__29enable_ifIXsr3std7is_sameIT1_bEE5valueEiE4typeELi0EEET0_SA_S7_RKNS0_12format_specsENS0_10locale_refE
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEbTnNSt3__29enable_ifIXsr3std7is_sameIT1_bEE5valueEiE4typeELi0EEET0_SA_S7_RKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEfTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEfTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEfTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_(m *base.Module, l0 int32, l1 float32)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEdTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEdTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEdTnNSt3__29enable_ifIXsr13is_fast_floatIT1_EE5valueEiE4typeELi0EEET0_SA_S7_(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEeTnNSt3__29enable_ifIXsr17is_floating_pointIT1_EE5valueEiE4typeELi0EEET0_SA_S7_NS0_12format_specsENS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEeTnNSt3__29enable_ifIXsr17is_floating_pointIT1_EE5valueEiE4typeELi0EEET0_SA_S7_NS0_12format_specsENS0_10locale_refE
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEEeTnNSt3__29enable_ifIXsr17is_floating_pointIT1_EE5valueEiE4typeELi0EEET0_SA_S7_NS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsE
func F__ZN3fmt3v126detail9write_ptrIcNS0_14basic_appenderIcEEmEET0_S5_T1_PKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcjNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcoNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE
func F__ZN3fmt3v126detail9write_locENS0_14basic_appenderIcEENS0_9loc_valueERKNS0_12format_specsENS0_10locale_refE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEjEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE
func F__ZNK3fmt3v126detail14digit_groupingIcE5applyINS0_14basic_appenderIcEEcEET_S7_NS0_17basic_string_viewIT0_EE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_15write_nonfiniteIcS5_EET0_S7_bNS0_12format_specsENS0_4signEEUlS5_E_EET1_SC_RKS8_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_
func F__ZN3fmt3v126detail9dragonbox10to_decimalIfEENS2_10decimal_fpIT_EES5_(m *base.Module, l0 int32, l1 float32)

//go:linkname F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_
func F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_
func F__ZN3fmt3v126detail9dragonbox10to_decimalIdEENS2_10decimal_fpIT_EES5_(m *base.Module, l0 int32, l1 float64)

//go:linkname F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_
func F__ZN3fmt3v126detail17write_significandINS0_14basic_appenderIcEEycTnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_iiT1_(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_
func F__ZZN3fmt3v126detail11write_fixedIcNS1_23fallback_digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_iT_RKNS0_12format_specsENS0_4signENS0_10locale_refEENKUlS6_E1_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEERZNS1_11write_bytesIcLS3_2ES5_EET1_S7_NS0_17basic_string_viewIcEERKNS0_12format_specsEEUlS5_E_EES7_S7_SC_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_
func F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_14big_decimal_fpEEET1_S8_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb
func F__ZN3fmt3v126detail14digit_groupingIcEC2ENS0_10locale_refEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEyEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEyEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEyEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEoEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEoEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail18write_int_noinlineIcNS0_14basic_appenderIcEEoEET0_S5_NS1_13write_int_argIT1_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail15format_hexfloatIdTnNSt3__29enable_ifIXntsr16is_double_doubleIT_EE5valueEiE4typeELi0EEEvS5_NS0_12format_specsERNS1_6bufferIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail15format_hexfloatIdTnNSt3__29enable_ifIXntsr16is_double_doubleIT_EE5valueEiE4typeELi0EEEvS5_NS0_12format_specsERNS1_6bufferIcEE
func F__ZN3fmt3v126detail15format_hexfloatIdTnNSt3__29enable_ifIXntsr16is_double_doubleIT_EE5valueEiE4typeELi0EEEvS5_NS0_12format_specsERNS1_6bufferIcEE(m *base.Module, l0 float64, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail12format_floatIdEEiT_iRKNS0_12format_specsEbRNS1_6bufferIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail12format_floatIdEEiT_iRKNS0_12format_specsEbRNS1_6bufferIcEE
func F__ZN3fmt3v126detail12format_floatIdEEiT_iRKNS0_12format_specsEbRNS1_6bufferIcEE(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_
func F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIfEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_
func F__ZZN3fmt3v126detail14do_write_floatIcNS1_14digit_groupingIcEENS0_14basic_appenderIcEENS1_9dragonbox10decimal_fpIdEEEET1_SA_RKT2_RKNS0_12format_specsENS0_4signEiNS0_10locale_refEENKUlS6_E_clES6_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_sum14check_sum_funcEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Item_sum14check_sum_funcEP3THDPP4Item
func F__ZN8Item_sum14check_sum_funcEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_
func F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler
func F__ZN15Item_sum_hybrid26fix_length_and_dec_numericEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm
func F__ZN24Item_func_unix_timestamp19get_timestamp_valueEPlPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb
func F__ZL17get_interval_infoPKcmPK15charset_info_stmPyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9Tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Tokenizer9get_tokenEPK15charset_info_st
func F__ZN9Tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_
func F__ZL17create_comparatorP11my_xpath_stiP15my_xpath_lex_stP4ItemS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL27my_xpath_parse_AdditiveExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27my_xpath_parse_AdditiveExprP11my_xpath_st
func F__ZL27my_xpath_parse_AdditiveExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F__ZL23my_xpath_parse_PathExprP11my_xpath_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL23my_xpath_parse_PathExprP11my_xpath_st
func F__ZL23my_xpath_parse_PathExprP11my_xpath_st(m *base.Module, l0 int32) int32

//go:linkname F_json_normalize github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_normalize
func F_json_normalize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_norm_value_raw_string_init github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_json_norm_value_raw_string_init
func F_json_norm_value_raw_string_init(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_json_norm_value_comp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_json_norm_value_comp
func F_json_norm_value_comp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi
func F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14Arg_comparator22compare_json_str_basicEP4ItemS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Arg_comparator22compare_json_str_basicEP4ItemS1_
func F__ZN14Arg_comparator22compare_json_str_basicEP4ItemS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_
func F__Z32create_object_and_handle_keywordP3THDP11st_mem_rootP16st_json_engine_tP4ListI19Json_schema_keywordES8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array
func F__Z26json_get_normalized_stringP16st_json_engine_tP6StringPiP11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8key_copyPhPKhPK6st_keyjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z8key_copyPhPKhPK6st_keyjb
func F__Z8key_copyPhPKhPK6st_keyjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z7key_cmpP16st_key_part_infoPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7key_cmpP16st_key_part_infoPKhj
func F__Z7key_cmpP16st_key_part_infoPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j
func F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23mariadb_error_read_onlyv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23mariadb_error_read_onlyv
func F__Z23mariadb_error_read_onlyv(m *base.Module)

//go:linkname F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj
func F__Z17mysql_lock_tablesP3THDP13st_mysql_lockj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lockb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE
func F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD
func F__Z16mysql_lock_mergeP13st_mysql_lockS0_P3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized
func F__Z16lock_schema_nameP3THDRK23Lex_ident_db_normalized(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16lock_object_nameP3THDN7MDL_key18enum_mdl_namespaceERK25st_mysql_const_lex_stringS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16lock_object_nameP3THDN7MDL_key18enum_mdl_namespaceERK25st_mysql_const_lex_stringS5_
func F__Z16lock_object_nameP3THDN7MDL_key18enum_mdl_namespaceERK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Global_read_lock23unlock_global_read_lockEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Global_read_lock23unlock_global_read_lockEP3THD
func F__ZN16Global_read_lock23unlock_global_read_lockEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD26set_binlog_flags_for_alterEh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD26set_binlog_flags_for_alterEh
func F__ZN3THD26set_binlog_flags_for_alterEh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18check_if_log_tablePK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18check_if_log_tablePK10TABLE_LIST
func F__Z18check_if_log_tablePK10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv
func F__ZN14HA_CREATE_INFO24check_if_valid_log_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9MYSQL_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9MYSQL_LOG5closeEj
func F__ZN9MYSQL_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK3THD21binlog_get_cache_mngrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3THD21binlog_get_cache_mngrEv
func F__ZNK3THD21binlog_get_cache_mngrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache
func F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN17binlog_cache_data23reset_for_engine_binlogEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17binlog_cache_data23reset_for_engine_binlogEv
func F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m *base.Module, l0 int32)

//go:linkname F__ZN17binlog_cache_data5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17binlog_cache_data5resetEv
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr
func F__ZL30binlog_commit_flush_stmt_cacheP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr
func F__ZL30binlog_commit_flush_xa_prepareP3THDbP17binlog_cache_mngr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11event_xid_t9serializeEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11event_xid_t9serializeEPcm
func F__ZN11event_xid_t9serializeEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb
func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log15set_write_errorEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log15set_write_errorEP3THDb
func F__ZN9Event_log15set_write_errorEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z11open_binlogP11st_io_cachePKcPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11open_binlogP11st_io_cachePKcPS2_
func F__Z11open_binlogP11st_io_cachePKcPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb
func F__ZN13MYSQL_BIN_LOG12find_log_posEP11st_log_infoPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob
func F__ZN13MYSQL_BIN_LOG13find_next_logEP11st_log_infob(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15use_trans_cachePK3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15use_trans_cachePK3THDb
func F__Z15use_trans_cachePK3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD29set_binlog_start_alter_seq_noEy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD29set_binlog_start_alter_seq_noEy
func F__ZN3THD29set_binlog_start_alter_seq_noEy(m *base.Module, l0 int32)

//go:linkname F__ZN3THD27binlog_start_trans_and_stmtEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD27binlog_start_trans_and_stmtEv
func F__ZN3THD27binlog_start_trans_and_stmtEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD26binlog_write_annotated_rowEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD26binlog_write_annotated_rowEb
func F__ZN3THD26binlog_write_annotated_rowEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb
func F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data
func F__Z31binlog_flush_pending_rows_eventP3THDbbP9Event_logP17binlog_cache_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32

//go:linkname F__Z17general_log_printP3THD19enum_server_commandPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17general_log_printP3THD19enum_server_commandPKcz
func F__Z17general_log_printP3THD19enum_server_commandPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17general_log_writeP3THD19enum_server_commandPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17general_log_writeP3THD19enum_server_commandPKcm
func F__Z17general_log_writeP3THD19enum_server_commandPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE
func F__ZN23Binlog_commit_by_rotate6commitEPN13MYSQL_BIN_LOG18group_commit_entryE(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE
func F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE
func F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m *base.Module, l0 int32)

//go:linkname F_compress2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_compress2
func F_compress2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm
func F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Format_description_log_event20master_version_splitC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN28Format_description_log_event20master_version_splitC2EPKc
func F__ZN28Format_description_log_event20master_version_splitC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15Query_log_eventC2EPKhmPK28Format_description_log_event14Log_event_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Query_log_eventC2EPKhmPK28Format_description_log_event14Log_event_type
func F__ZN15Query_log_eventC2EPKhmPK28Format_description_log_event14Log_event_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event
func F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Table_map_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_map_log_eventD2Ev
func F__ZN19Table_map_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z19append_query_stringPK15charset_info_stP6StringPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19append_query_stringPK15charset_info_stP6StringPKcmb
func F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN14Rows_log_event16write_compressedEP16Log_event_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Rows_log_event16write_compressedEP16Log_event_writer
func F__ZN14Rows_log_event16write_compressedEP16Log_event_writer(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_
func F__ZN19Table_map_log_event18init_charset_fieldEPFbP16Binlog_type_infoP5FieldENS_28Optional_metadata_field_typeES6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25decimal_operation_resultsiPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25decimal_operation_resultsiPKcS0_
func F__Z25decimal_operation_resultsiPKcS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10my_decimal9to_binaryEPhitj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10my_decimal9to_binaryEPhitj
func F__ZNK10my_decimal9to_binaryEPhitj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_
func F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18my_decimal2secondsPK10my_decimalPyPmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18my_decimal2secondsPK10my_decimalPyPmS3_
func F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode
func F__Z14my_decimal2intjPK12st_decimal_tbPx18decimal_round_mode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN10my_decimalC2EP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10my_decimalC2EP5Field
func F__ZN10my_decimalC2EP5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_net_write_command github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_net_write_command
func F_net_write_command(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__ZN7SEL_ARG19increment_use_countEl github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7SEL_ARG19increment_use_countEl
func F__ZN7SEL_ARG19increment_use_countEl(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM
func F__ZN10SEL_IMERGEC2EPS_jP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi
func F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10SQL_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECTD2Ev
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7SEL_ARG5cloneEP15RANGE_OPT_PARAMPS_PS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7SEL_ARG5cloneEP15RANGE_OPT_PARAMPS_PS2_
func F__ZN7SEL_ARG5cloneEP15RANGE_OPT_PARAMPS_PS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Json_writer_object3addEPKcd
func F__ZN18Json_writer_object3addEPKcd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE
func F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int32

//go:linkname F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Json_writer_object14add_table_nameEPK5TABLE
func F__ZN18Json_writer_object14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_
func F__ZL30check_group_min_max_predicatesP4ItemP10Item_fieldN5Field9imagetypeEPbS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL23get_sel_arg_for_keypartP5FieldP7SEL_ARGPS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL23get_sel_arg_for_keypartP5FieldP7SEL_ARGPS2_
func F__ZL23get_sel_arg_for_keypartP5FieldP7SEL_ARGPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG
func F__ZL20find_used_partitionsP19st_part_prune_paramP7SEL_ARG(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item
func F__ZN14Item_bool_func12get_mm_partsEP15RANGE_OPT_PARAMP5FieldN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item
func F__ZNK5Field25can_optimize_scalar_rangeEPK15RANGE_OPT_PARAMPK8KEY_PARTPK14Item_bool_func20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item
func F__ZN5Field35stored_field_make_mm_leaf_truncatedEP15RANGE_OPT_PARAM20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item
func F__ZN5Field25stored_field_make_mm_leafEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item
func F__ZN5Field31stored_field_make_mm_leaf_exactEP15RANGE_OPT_PARAMP8KEY_PART20scalar_comparison_opP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK7SEL_ARG19number_of_eq_groupsEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK7SEL_ARG19number_of_eq_groupsEj
func F__ZNK7SEL_ARG19number_of_eq_groupsEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG6insertEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7SEL_ARG6insertEPS_
func F__ZN7SEL_ARG6insertEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG10find_rangeEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7SEL_ARG10find_rangeEPS_
func F__ZN7SEL_ARG10find_rangeEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG11tree_deleteEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7SEL_ARG11tree_deleteEPS_
func F__ZN7SEL_ARG11tree_deleteEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN26QUICK_GROUP_MIN_MAX_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN26QUICK_GROUP_MIN_MAX_SELECTD2Ev
func F__ZN26QUICK_GROUP_MIN_MAX_SELECTD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN23QUICK_INDEX_SORT_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN23QUICK_INDEX_SORT_SELECTD2Ev
func F__ZN23QUICK_INDEX_SORT_SELECTD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN7SEL_ARG9free_treeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7SEL_ARG9free_treeEv
func F__ZN7SEL_ARG9free_treeEv(m *base.Module, l0 int32)

//go:linkname F__ZL7eq_treeP7SEL_ARGS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL7eq_treeP7SEL_ARGS0_
func F__ZL7eq_treeP7SEL_ARGS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7SEL_ARG8copy_minEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7SEL_ARG8copy_minEPS_
func F__ZN7SEL_ARG8copy_minEPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK7SEL_ARG7is_sameEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7SEL_ARG7is_sameEPKS_
func F__ZNK7SEL_ARG7is_sameEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field
func F__ZL24subst_vcol_if_compatibleP18Vcol_subst_contextP14Item_bool_funcPP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option
func F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_
func F__Z26sql_backup_definition_filePK25st_mysql_const_lex_stringPS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb
func F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook
func F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_
func F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Protocol13end_statementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol13end_statementEv
func F__ZN8Protocol13end_statementEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Protocol_text36store_field_metadata_for_list_fieldsEPK3THDP5FieldPK10TABLE_LISTj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Protocol_text36store_field_metadata_for_list_fieldsEPK3THDP5FieldPK10TABLE_LISTj
func F__ZN13Protocol_text36store_field_metadata_for_list_fieldsEPK3THDP5FieldPK10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Protocol10wire_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol10wire_writeEv
func F__ZN8Protocol10wire_writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE
func F__ZN8Protocol19send_result_set_rowEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__ZN10Rpl_filter5db_okEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Rpl_filter5db_okEPKc
func F__ZN10Rpl_filter5db_okEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sys_var5checkEP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sys_var5checkEP3THDP7set_var
func F__ZN7sys_var5checkEP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZNK7sys_var9value_ptrEP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64

//go:linkname F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string
func F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20throw_bounds_warningP3THDPKcbbx github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20throw_bounds_warningP3THDPKcbbx
func F__Z20throw_bounds_warningP3THDPKcbbx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb
func F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry9constructEP15Geometry_bufferPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8Geometry9constructEP15Geometry_bufferPKcj
func F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver
func F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17append_json_pointP6StringjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17append_json_pointP6StringjPKc
func F__ZL17append_json_pointP6StringjPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64)

//go:linkname F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String
func F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11Gis_polygon18init_from_opresultEP6StringPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11Gis_polygon18init_from_opresultEP6StringPKcj
func F__ZN11Gis_polygon18init_from_opresultEP6StringPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15sp_cache_removePP8sp_cachePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15sp_cache_removePP8sp_cachePP7sp_head
func F__Z15sp_cache_removePP8sp_cachePP7sp_head(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22sp_cache_enforce_limitP8sp_cachem github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z22sp_cache_enforce_limitP8sp_cachem
func F__Z22sp_cache_enforce_limitP8sp_cachem(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Sp_caches15sp_caches_clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sp_caches15sp_caches_clearEv
func F__ZN9Sp_caches15sp_caches_clearEv(m *base.Module, l0 int32)

//go:linkname F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE
func F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head
func F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15start_new_transD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15start_new_transD2Ev
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNK23Sp_handler_package_spec24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK23Sp_handler_package_spec24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name
func F__ZNK23Sp_handler_package_spec24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL26open_proc_table_for_updateP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26open_proc_table_for_updateP3THD
func F__ZL26open_proc_table_for_updateP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST
func F__Z19sp_add_used_routineP17Query_tables_listP11Query_arenaPK7MDL_keyPK10Sp_handlerP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK10Sp_handler16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10Sp_handler16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head
func F__ZNK10Sp_handler16sp_cache_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12Item_splocal20append_value_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Item_splocal20append_value_for_logEP3THDP6String
func F__ZN12Item_splocal20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20sp_prepare_func_itemEPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD20sp_prepare_func_itemEPP4Itemj
func F__ZN3THD20sp_prepare_func_itemEPP4Itemj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12sp_eval_exprEP5FieldPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD12sp_eval_exprEP5FieldPP4Item
func F__ZN3THD12sp_eval_exprEP5FieldPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN17Lex_ident_routine21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZN7sp_headD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7sp_headD2Ev
func F__ZN7sp_headD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN10sp_packageD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10sp_packageD2Ev
func F__ZN10sp_packageD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type
func F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE
func F__ZNK7sp_head19create_result_fieldEjPK25st_mysql_const_lex_stringRK17Column_definitionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label
func F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name
func F__ZNK7sp_head33check_standalone_routine_end_nameEPK7sp_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string
func F__ZN11sp_pcontext12add_variableEP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb
func F__ZNK11sp_pcontext11find_cursorEPK25st_mysql_const_lex_stringPjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK19Row_definition_list9deep_copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK19Row_definition_list9deep_copyEP3THD
func F__ZNK19Row_definition_list9deep_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9sp_cursor5closeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9sp_cursor5closeEP3THD
func F__ZN9sp_cursor5closeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9sp_cursor7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9sp_cursor7destroyEv
func F__ZN9sp_cursor7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16acl_authenticateP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16acl_authenticateP3THDj
func F__Z16acl_authenticateP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE
func F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18Locked_tables_list13reopen_tablesEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Locked_tables_list13reopen_tablesEP3THDb
func F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function
func F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18close_thread_tableP3THDPP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18close_thread_tableP3THDPP5TABLE
func F__Z18close_thread_tableP3THDPP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm
func F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z12flush_tablesP3THD17flush_tables_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12flush_tablesP3THD17flush_tables_type
func F__Z12flush_tablesP3THD17flush_tables_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29close_thread_tables_for_queryP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29close_thread_tables_for_queryP3THD
func F__Z29close_thread_tables_for_queryP3THD(m *base.Module, l0 int32)

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z12unique_tableP3THDP10TABLE_LISTS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12unique_tableP3THDP10TABLE_LISTS2_j
func F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13tdc_open_viewP3THDP10TABLE_LISTj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z13tdc_open_viewP3THDP10TABLE_LISTj
func F__Z13tdc_open_viewP3THDP10TABLE_LISTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Locked_tables_list18init_locked_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list18init_locked_tablesEP3THD
func F__ZN18Locked_tables_list18init_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Locked_tables_list5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list5resetEv
func F__ZN18Locked_tables_list5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD
func F__ZN18Locked_tables_list20unlock_locked_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj
func F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej
func F__Z11open_ltableP3THDP10TABLE_LIST13thr_lock_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy
func F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb
func F__Z23close_tables_for_reopenP3THDPP10TABLE_LISTRK13MDL_savepointb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh
func F__Z26prepare_fk_prelocking_listP3THDP17Query_tables_listP10TABLE_LISTPbh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z11lock_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11lock_tablesP3THDP10TABLE_LISTjj
func F__Z11lock_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy
func F__Z20open_and_lock_tablesP3THDRK14DDL_options_stP10TABLE_LISTbjP19Prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj
func F__Z30open_normal_and_derived_tablesP3THDP10TABLE_LISTjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej
func F__Z17find_item_in_listP4ItemR4ListIS_EPj27find_item_error_report_typeP20enum_resolution_typej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb
func F__Z12setup_tablesP3THDP23Name_resolution_contextP4ListI10TABLE_LISTEPS4_RS5_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E
func F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb
func F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLEPP5FieldR4ListI4ItemEb14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18close_mysql_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18close_mysql_tablesP3THD
func F__Z18close_mysql_tablesP3THD(m *base.Module, l0 int32)

//go:linkname F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup
func F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE24open_hlindexes_for_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE24open_hlindexes_for_writeEv
func F__ZN5TABLE24open_hlindexes_for_writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache6unlockEv
func F__ZN11Query_cache6unlockEv(m *base.Module)

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache13end_of_resultEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache13end_of_resultEP3THD
func F__ZN11Query_cache13end_of_resultEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache16invalidate_tableEP3THDPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Query_cache16invalidate_tableEP3THDPhm
func F__ZN11Query_cache16invalidate_tableEP3THDPhm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache14allocate_blockEmcm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache14allocate_blockEmcm
func F__ZN11Query_cache14allocate_blockEmcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc
func F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F_my_get_stack_bounds github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F_my_get_stack_bounds
func F_my_get_stack_bounds(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15new_Cached_itemP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15new_Cached_itemP3THDP4Itemb
func F__Z15new_Cached_itemP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item
func F__ZN14Item_subselect10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb
func F__ZN14Item_subselect18recalc_used_tablesEP13st_select_lexb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex
func F__ZN17Item_in_subselectC2EP3THDP4ItemP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy
func F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F__ZN11Ordered_key6lookupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Ordered_key6lookupEv
func F__ZN11Ordered_key6lookupEv(m *base.Module, l0 int32) int32

//go:linkname F_thd_get_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thd_get_ha_data
func F_thd_get_ha_data(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_set_ha_data github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_set_ha_data
func F_thd_set_ha_data(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THDC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THDC2Eybb
func F__ZN3THDC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3THD4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD4initEv
func F__ZN3THD4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN15sp_cursor_arrayD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15sp_cursor_arrayD2Ev
func F__ZN15sp_cursor_arrayD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN3THD20raise_warning_printfEjz github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD20raise_warning_printfEjz
func F__ZN3THD20raise_warning_printfEjz(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX
func F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13add_to_statusP17system_status_varS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13add_to_statusP17system_status_varS0_
func F__Z13add_to_statusP17system_status_varS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD7cleanupEv
func F__ZN3THD7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD21print_aborted_warningEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD21print_aborted_warningEjPKc
func F__ZN3THD21print_aborted_warningEjPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_kill_level github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_kill_level
func F_thd_kill_level(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD12killed_errnoEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD12killed_errnoEv
func F__ZN3THD12killed_errnoEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD31killed_for_exceeding_limit_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD31killed_for_exceeding_limit_rowsEv
func F__ZN3THD31killed_for_exceeding_limit_rowsEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD19cleanup_after_queryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD19cleanup_after_queryEv
func F__ZN3THD19cleanup_after_queryEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Query_arena10free_itemsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_arena10free_itemsEv
func F__ZN11Query_arena10free_itemsEv(m *base.Module, l0 int32)

//go:linkname F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_
func F__ZNK3THD14convert_stringEP19st_mysql_lex_stringPK15charset_info_stPKcmS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK3THD15copy_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK3THD15copy_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm
func F__ZNK3THD15copy_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st
func F__ZNK3THD18to_ident_sys_allocEP16Lex_ident_sys_stPK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD21give_protection_errorEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD21give_protection_errorEv
func F__ZN3THD21give_protection_errorEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD17add_changed_tableEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3THD17add_changed_tableEP5TABLE
func F__ZN3THD17add_changed_tableEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb
func F__ZN3THD28make_explain_json_field_listER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3THD23make_explain_field_listER4ListI4ItemEhb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD23make_explain_field_listER4ListI4ItemEhb
func F__ZN3THD23make_explain_field_listER4ListI4ItemEhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN3THD19push_final_warningsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD19push_final_warningsEv
func F__ZN3THD19push_final_warningsEv(m *base.Module, l0 int32)

//go:linkname F__ZN9Statement24restore_backup_statementEPS_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9Statement24restore_backup_statementEPS_S0_
func F__ZN9Statement24restore_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Statement16push_active_stmtE15active_dml_stmt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Statement16push_active_stmtE15active_dml_stmt
func F__ZN9Statement16push_active_stmtE15active_dml_stmt(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Statement_map6insertEP3THDP9Statement github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Statement_map6insertEP3THDP9Statement
func F__ZN13Statement_map6insertEP3THDP9Statement(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext
func F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12get_rcontextERK16sp_rcontext_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD12get_rcontextERK16sp_rcontext_addr
func F__ZN3THD12get_rcontextERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK16Security_context17priv_user_matchesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Security_context17priv_user_matchesEPKS_
func F__ZNK16Security_context17priv_user_matchesEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F_thd_progress_report github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_thd_progress_report
func F_thd_progress_report(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZL17thd_send_progressP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17thd_send_progressP3THD
func F__ZL17thd_send_progressP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3THD41commit_whole_transaction_and_close_tablesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD41commit_whole_transaction_and_close_tablesEv
func F__ZN3THD41commit_whole_transaction_and_close_tablesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15start_new_transC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15start_new_transC2EP3THD
func F__ZN15start_new_transC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN3THD31binlog_current_query_unfilteredEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD31binlog_current_query_unfilteredEv
func F__ZN3THD31binlog_current_query_unfilteredEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor
func F__Z17mysql_open_cursorP3THDP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z8cdestroyP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z8cdestroyP18Server_side_cursor
func F__Z8cdestroyP18Server_side_cursor(m *base.Module, l0 int32)

//go:linkname F__Z11load_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11load_db_optP3THDPKcP23Schema_specification_st
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st
func F__Z19load_db_opt_by_nameP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24get_default_db_collationP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24get_default_db_collationP3THDPKc
func F__Z24get_default_db_collationP3THDPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24mysql_create_db_internalP3THDRK12Lex_ident_dbRK14DDL_options_stP23Schema_specification_stb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24mysql_create_db_internalP3THDRK12Lex_ident_dbRK14DDL_options_stP23Schema_specification_stb
func F__ZL24mysql_create_db_internalP3THDRK12Lex_ident_dbRK14DDL_options_stP23Schema_specification_stb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb
func F__ZL20mysql_rm_db_internalP3THDRK12Lex_ident_dbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL12write_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL12write_db_optP3THDPKcP23Schema_specification_st
func F__ZL12write_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8my_rmdirPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL8my_rmdirPKc
func F__ZL8my_rmdirPKc(m *base.Module, l0 int32) int32

//go:linkname F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22check_db_dir_existencePKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22check_db_dir_existencePKc
func F__Z22check_db_dir_existencePKc(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler19ha_index_or_rnd_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler19ha_index_or_rnd_endEv
func F__ZN7handler19ha_index_or_rnd_endEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST
func F__ZL20mysql_derived_createP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL18mysql_derived_fillP3THDP3LEXP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18mysql_derived_fillP3THDP3LEXP10TABLE_LIST
func F__ZL18mysql_derived_fillP3THDP3LEXP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Sql_condition24set_builtin_message_textEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Sql_condition24set_builtin_message_textEPKc
func F__ZN13Sql_condition24set_builtin_message_textEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Diagnostics_areaC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Diagnostics_areaC2Eybb
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN12Warning_infoD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Warning_infoD2Ev
func F__ZN12Warning_infoD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z20mysqld_show_warningsP3THDm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20mysqld_show_warningsP3THDm
func F__Z20mysqld_show_warningsP3THDm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24convert_error_to_warningP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24convert_error_to_warningP3THD
func F__Z24convert_error_to_warningP3THD(m *base.Module, l0 int32)

//go:linkname F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER
func F__Z13mysql_ha_openP3THDP10TABLE_LISTP11SQL_HANDLER(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20mysql_ha_close_tableP11SQL_HANDLER github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20mysql_ha_close_tableP11SQL_HANDLER
func F__ZL20mysql_ha_close_tableP11SQL_HANDLER(m *base.Module, l0 int32)

//go:linkname F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string
func F__ZL21mysql_ha_find_handlerP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b
func F__ZL25mysql_ha_fix_cond_and_keyP11SQL_HANDLER18enum_ha_read_modesPKcP4ListI4ItemE16ha_rkey_functionPS5_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST
func F__Z18mysql_ha_rm_tablesP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24mysql_ha_cleanup_no_freeP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24mysql_ha_cleanup_no_freeP3THD
func F__Z24mysql_ha_cleanup_no_freeP3THD(m *base.Module, l0 int32)

//go:linkname F__Z19prepare_for_replaceP5TABLE15enum_duplicatesb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19prepare_for_replaceP5TABLE15enum_duplicatesb
func F__Z19prepare_for_replaceP5TABLE15enum_duplicatesb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb
func F__Z20mysql_prepare_insertP3THDP10TABLE_LISTR4ListI4ItemEPS5_S6_S6_15enum_duplicatesbPPS4_bPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__ZN12Write_record12write_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Write_record12write_recordEv
func F__ZN12Write_record12write_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates
func F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_
func F__ZN12Write_recordC2EP3THDP5TABLEP12st_copy_infobbP13select_resultPFiPvS8_ES8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z27mysql_insert_select_prepareP3THDP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27mysql_insert_select_prepareP3THDP13select_result
func F__Z27mysql_insert_select_prepareP3THDP13select_result(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st
func F__ZL24binlog_show_create_tableP3THDP5TABLEP22Table_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string
func F__Z11dd_frm_typeP3THDPcP25st_mysql_const_lex_stringP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b
func F__ZN10Alter_info14add_alter_listEP3THD25st_mysql_const_lex_stringS2_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22add_virtual_expressionP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22add_virtual_expressionP3THDP4Item
func F__Z22add_virtual_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9lex_startP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z9lex_startP3THD
func F__Z9lex_startP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN15LEX_MASTER_INFO5resetEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN15LEX_MASTER_INFO5resetEb
func F__ZN15LEX_MASTER_INFO5resetEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Lex_input_stream4initEP3THDPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Lex_input_stream4initEP3THDPcm
func F__ZN16Lex_input_stream4initEP3THDPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_wc_mb_utf8mb3_escape github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_wc_mb_utf8mb3_escape
func F_my_wc_mb_utf8mb3_escape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10Yacc_stateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Yacc_stateD2Ev
func F__ZN10Yacc_stateD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident
func F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE
func F__ZN13st_select_lex19set_item_list_namesEP4ListI13Lex_ident_sysE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex15setup_ref_arrayEP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex15setup_ref_arrayEP3THDj
func F__ZN13st_select_lex15setup_ref_arrayEP3THDj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit5printEP6String15enum_query_type
func F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type
func F__ZN13st_select_lex11print_orderEP6StringP8st_order15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type
func F__ZN13st_select_lex11print_limitEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex31optimize_unflattened_subqueriesEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex31optimize_unflattened_subqueriesEb
func F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query
func F__ZN18st_select_lex_unit18save_union_explainEP13Explain_query(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex16save_leaf_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16save_leaf_tablesEP3THD
func F__ZN13st_select_lex16save_leaf_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX25restore_set_statement_varEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25restore_set_statement_varEv
func F__ZN3LEX25restore_set_statement_varEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX10alloc_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX10alloc_unitEv
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex
func F__ZN3LEX30wrap_select_chain_into_derivedEP13st_select_lex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX12push_contextEP23Name_resolution_context github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX12push_contextEP23Name_resolution_context
func F__ZN3LEX12push_contextEP23Name_resolution_context(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX16sp_continue_loopEP3THDP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX16sp_continue_loopEP3THDP8sp_label
func F__ZN3LEX16sp_continue_loopEP3THDP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX25create_item_ident_nospvarEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_
func F__ZN3LEX23create_item_ident_fieldEP3THDRK16Lex_ident_sys_stS4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_
func F__ZN3LEX27create_item_spvar_row_fieldEP3THDPK19Sp_rcontext_handlerPK13Lex_ident_sysS7_P11sp_variablePKcSB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident
func F__ZN3LEX24create_item_func_nextvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident
func F__ZN3LEX24create_item_func_lastvalEP3THDP11Table_ident(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex14set_nest_levelEi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_select_lex14set_nest_levelEi
func F__ZN13st_select_lex14set_nest_levelEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE
func F__ZN3LEX27make_item_func_call_genericEP3THDRK12Lex_ident_dbRK17Lex_ident_routineP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD
func F__ZNK11Lex_trim_st23make_item_func_trim_stdEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_
func F__ZN3LEX30create_item_qualified_asteriskEP3THDPK16Lex_ident_sys_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15Lex_select_lock6set_toEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Lex_select_lock6set_toEP13st_select_lex
func F__ZN15Lex_select_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX15select_finalizeEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX15select_finalizeEP18st_select_lex_unit
func F__ZN3LEX15select_finalizeEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE
func F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13get_key_cachePK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13get_key_cachePK25st_mysql_const_lex_string
func F__Z13get_key_cachePK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_
func F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29get_or_create_optimizer_costsPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z29get_or_create_optimizer_costsPKcm
func F__Z29get_or_create_optimizer_costsPKcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7XML_TAGC2EiRK6StringS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7XML_TAGC2EiRK6StringS2_
func F__ZN7XML_TAGC2EiRK6StringS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9READ_INFO9next_lineEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9READ_INFO9next_lineEv
func F__ZN9READ_INFO9next_lineEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9READ_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN9READ_INFOD2Ev
func F__ZN9READ_INFOD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN9READ_INFO17read_fixed_lengthEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9READ_INFO17read_fixed_lengthEv
func F__ZN9READ_INFO17read_fixed_lengthEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9READ_INFO10read_fieldEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9READ_INFO10read_fieldEPK15charset_info_st
func F__ZN9READ_INFO10read_fieldEPK15charset_info_st(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9READ_INFO10read_valueEiP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9READ_INFO10read_valueEiP6String
func F__ZN9READ_INFO10read_valueEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z17my_locale_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17my_locale_by_nameRK25st_mysql_const_lex_string
func F__Z17my_locale_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z20reload_acl_and_cacheP3THDyP10TABLE_LISTPi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20reload_acl_and_cacheP3THDyP10TABLE_LISTPi
func F__Z20reload_acl_and_cacheP3THDyP10TABLE_LISTPi(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_
func F__Z13search_topicsP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPS8_SB_SB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi
func F__Z14search_keywordP3THDP5TABLEP13st_find_fieldP10SQL_SELECTPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_
func F__Z22get_topics_for_keywordP3THDP5TABLES2_P13st_find_fieldsP4ListI6StringEPS6_S9_S9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs
func F__Z17search_categoriesP3THDP5TABLEP13st_find_fieldP10SQL_SELECTP4ListI6StringEPs(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26get_all_items_for_categoryP3THDP5TABLEP5FieldP10SQL_SELECTP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26get_all_items_for_categoryP3THDP5TABLEP5FieldP10SQL_SELECTP4ListI6StringE
func F__Z26get_all_items_for_categoryP3THDP5TABLEP5FieldP10SQL_SELECTP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19send_variant_2_listP11st_mem_rootP8ProtocolP4ListI6StringEPKcPS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19send_variant_2_listP11st_mem_rootP8ProtocolP4ListI6StringEPKcPS4_
func F__Z19send_variant_2_listP11st_mem_rootP8ProtocolP4ListI6StringEPKcPS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi
func F__Z21prepare_simple_selectP3THDP4ItemP5TABLEPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZL13send_header_2P8Protocolb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL13send_header_2P8Protocolb
func F__ZL13send_header_2P8Protocolb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b
func F__ZL17mysql_admin_tableP3THDP10TABLE_LISTP15st_ha_check_optPK25st_mysql_const_lex_string13thr_lock_typebbjPFiS0_S2_S4_EM7handlerFiS0_S4_ESA_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__ZN22Sql_cmd_optimize_table7executeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN22Sql_cmd_optimize_table7executeEP3THD
func F__ZN22Sql_cmd_optimize_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD22reset_for_next_commandEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD22reset_for_next_commandEb
func F__ZN3THD22reset_for_next_commandEb(m *base.Module, l0 int32)

//go:linkname F__Z11alloc_queryP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11alloc_queryP3THDPKcm
func F__Z11alloc_queryP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11mysql_parseP3THDPcjP12Parser_state github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11mysql_parseP3THDPcjP12Parser_state
func F__Z11mysql_parseP3THDPcjP12Parser_state(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18log_slow_statementP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18log_slow_statementP3THD
func F__Z18log_slow_statementP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type
func F__ZN10TABLE_LIST14init_one_tableEPK25st_mysql_const_lex_stringS2_S2_13thr_lock_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL8sql_killP3THDy12killed_state11killed_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL8sql_killP3THDy12killed_state11killed_type
func F__ZL8sql_killP3THDy12killed_state11killed_type(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string
func F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z18sp_process_definerP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18sp_process_definerP3THD
func F__Z18sp_process_definerP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z22create_default_definerP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22create_default_definerP3THDb
func F__Z22create_default_definerP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL13do_execute_spP3THDP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL13do_execute_spP3THDP7sp_head
func F__ZL13do_execute_spP3THDP7sp_head(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z30run_set_statement_if_requestedP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z30run_set_statement_if_requestedP3THDP3LEX
func F__Z30run_set_statement_if_requestedP3THDP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15insert_precheckP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15insert_precheckP3THDP10TABLE_LIST
func F__Z15insert_precheckP3THDP10TABLE_LIST(m *base.Module, l0 int32) int32

//go:linkname F__Z18check_ident_lengthPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18check_ident_lengthPK25st_mysql_const_lex_string
func F__Z18check_ident_lengthPK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN12DBNameBufferC2ERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12DBNameBufferC2ERK25st_mysql_const_lex_stringb
func F__ZN12DBNameBufferC2ERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28check_fk_parent_table_accessP3THDP14HA_CREATE_INFOP10Alter_infoRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z28check_fk_parent_table_accessP3THDP14HA_CREATE_INFOP10Alter_infoRK25st_mysql_const_lex_string
func F__Z28check_fk_parent_table_accessP3THDP14HA_CREATE_INFOP10Alter_infoRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19check_stack_overrunP3THDlPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19check_stack_overrunP3THDlPh
func F__Z19check_stack_overrunP3THDlPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb
func F__Z11add_to_listP3THDR10SQL_I_ListI8st_orderEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14normalize_condP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14normalize_condP3THDP4Item
func F__Z14normalize_condP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17negate_expressionP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17negate_expressionP3THDP4Item
func F__Z17negate_expressionP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info
func F__Z33generate_partition_syntax_for_frmP3THDP14partition_infoPjP14HA_CREATE_INFOP10Alter_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK14partition_info13gen_part_typeEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK14partition_info13gen_part_typeEP3THDP6String
func F__ZNK14partition_info13gen_part_typeEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22partition_key_modifiedP5TABLEPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22partition_key_modifiedP5TABLEPK9st_bitmap
func F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_
func F__Z21prep_alter_part_tableP3THDP5TABLEP10Alter_infoP14HA_CREATE_INFOPbS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST
func F__Z26fast_alter_partition_tableP3THDP5TABLEP10Alter_infoP15Alter_table_ctxP14HA_CREATE_INFOP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list
func F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21create_partition_namePcmPKcS1_jb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_partition_namePcmPKcS1_jb
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j
func F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z32get_partition_field_store_lengthP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z32get_partition_field_store_lengthP5Field
func F__Z32get_partition_field_store_lengthP5Field(m *base.Module, l0 int32) int32

//go:linkname F__ZL23get_part_id_linear_hashP14partition_infojP4ItemPjPx github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23get_part_id_linear_hashP14partition_infojP4ItemPjPx
func F__ZL23get_part_id_linear_hashP14partition_infojP4ItemPjPx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi
func F__Z15plugin_is_readyPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi
func F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi
func F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z13plugin_unlockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13plugin_unlockP3THDP13st_plugin_int
func F__Z13plugin_unlockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19plugin_deinitializeP13st_plugin_intb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19plugin_deinitializeP13st_plugin_intb
func F__ZL19plugin_deinitializeP13st_plugin_intb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL10plugin_delP13st_plugin_intj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10plugin_delP13st_plugin_intj
func F__ZL10plugin_delP13st_plugin_intj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m
func F__ZL10plugin_addP11st_mem_rootbPK25st_mysql_const_lex_stringPS1_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17cleanup_variablesP16system_variables github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL17cleanup_variablesP16system_variables
func F__ZL17cleanup_variablesP16system_variables(m *base.Module, l0 int32)

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN18Prepared_statementC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Prepared_statementC2EP3THD
func F__ZN18Prepared_statementC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Prepared_statement7prepareEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Prepared_statement7prepareEPKcj
func F__ZN18Prepared_statement7prepareEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9StatementC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9StatementC2Ev
func F__ZN9StatementC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String
func F__ZN17Lex_prepared_stmt22get_dynamic_sql_stringEP3THDP25st_mysql_const_lex_stringP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22mysql_sql_stmt_prepareP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22mysql_sql_stmt_prepareP3THD
func F__Z22mysql_sql_stmt_prepareP3THD(m *base.Module, l0 int32)

//go:linkname F__Z22reinit_stmt_before_useP3THDP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22reinit_stmt_before_useP3THDP3LEX
func F__Z22reinit_stmt_before_useP3THDP3LEX(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25mysql_stmt_execute_commonP3THDmPhS1_mbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL25mysql_stmt_execute_commonP3THDmPhS1_mbbb
func F__ZL25mysql_stmt_execute_commonP3THDmPhS1_mbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_
func F__ZN18Prepared_statement12execute_loopEP6StringbP13select_resultPP18Server_side_cursorRK10InstrSlicePhSA_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL22mysql_sql_stmt_executeP3THDRK13Lex_ident_sysPKcbP13select_resultPP18Server_side_cursor github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22mysql_sql_stmt_executeP3THDRK13Lex_ident_sysPKcbP13select_resultPP18Server_side_cursor
func F__ZL22mysql_sql_stmt_executeP3THDRK13Lex_ident_sysPKcbP13select_resultPP18Server_side_cursor(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN18Prepared_statementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statementD2Ev
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z19mysql_rename_tablesP3THDP10TABLE_LISTbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19mysql_rename_tablesP3THDP10TABLE_LISTbb
func F__Z19mysql_rename_tablesP3THDP10TABLE_LISTbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAMD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20TRIGGER_RENAME_PARAMD2Ev
func F__ZN20TRIGGER_RENAME_PARAMD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN20Dep_analysis_context18create_table_valueEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20Dep_analysis_context18create_table_valueEP10TABLE_LIST
func F__ZN20Dep_analysis_context18create_table_valueEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14check_equalityP20Dep_analysis_contextPP15Dep_module_exprjP14Item_bool_funcP4ItemS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14check_equalityP20Dep_analysis_contextPP15Dep_module_exprjP14Item_bool_funcP4ItemS7_
func F__ZL14check_equalityP20Dep_analysis_contextPP15Dep_module_exprjP14Item_bool_funcP4ItemS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E
func F__ZL15add_module_exprP20Dep_analysis_contextPP15Dep_module_exprjP15Dep_value_fieldP4ItemP4ListIS4_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN13st_join_table24build_range_rowid_filterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13st_join_table24build_range_rowid_filterEv
func F__ZN13st_join_table24build_range_rowid_filterEv(m *base.Module, l0 int32) int32

//go:linkname F__Z13handle_selectP3THDP3LEXP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13handle_selectP3THDP3LEXP13select_resulty
func F__Z13handle_selectP3THDP3LEXP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN4JOIN8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4JOIN8optimizeEv
func F__ZN4JOIN8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb
func F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb
func F__Z17count_field_typesP13st_select_lexP15TMP_TABLE_PARAMR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb
func F__ZL16change_group_refP3THDP9Item_funcP8st_orderPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b
func F__ZL17build_equal_itemsP4JOINP4ItemP10COND_EQUALP4ListI10TABLE_LISTEbPS4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL24propagate_cond_constantsP3THDP6I_ListI8COND_CMPEP4ItemS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24propagate_cond_constantsP3THDP6I_ListI8COND_CMPEP4ItemS6_
func F__ZL24propagate_cond_constantsP3THDP6I_ListI8COND_CMPEP4ItemS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby
func F__ZL18create_ref_for_keyP4JOINP13st_join_tableP8keyuse_tby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE
func F__Z23is_indexed_agg_distinctP4JOINP4ListI10Item_fieldE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11choose_planP4JOINyP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11choose_planP4JOINyP10TABLE_LIST
func F__Z11choose_planP4JOINyP10TABLE_LIST(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZL27find_indexes_matching_orderP4JOINP5TABLEP8st_orderP6BitmapILj64EE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL27find_indexes_matching_orderP4JOINP5TABLEP8st_orderP6BitmapILj64EE
func F__ZL27find_indexes_matching_orderP4JOINP5TABLEP8st_orderP6BitmapILj64EE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj
func F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_
func F__ZL24test_if_cheaper_orderingbPK13st_join_tableP8st_orderP5TABLE6BitmapILj64EEiyPiS8_PyPdPjSB_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__ZL16join_read_systemP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16join_read_systemP13st_join_table
func F__ZL16join_read_systemP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__ZL15join_read_constP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15join_read_constP13st_join_table
func F__ZL15join_read_constP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string
func F__ZN16Create_tmp_table5startEP3THDP15TMP_TABLE_PARAMPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb
func F__ZN16Create_tmp_table8finalizeEP3THDP5TABLEP15TMP_TABLE_PARAMbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4JOIN4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN4execEv
func F__ZN4JOIN4execEv(m *base.Module, l0 int32) int32

//go:linkname F__Z19mysql_explain_unionP3THDP18st_select_lex_unitP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z19mysql_explain_unionP3THDP18st_select_lex_unitP13select_result
func F__Z19mysql_explain_unionP3THDP18st_select_lex_unitP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN7cleanupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN7cleanupEb
func F__ZN4JOIN7cleanupEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11copy_fieldsP15TMP_TABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11copy_fieldsP15TMP_TABLE_PARAM
func F__Z11copy_fieldsP15TMP_TABLE_PARAM(m *base.Module, l0 int32)

//go:linkname F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj
func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE
func F__ZN17Virtual_tmp_table32sp_set_all_fields_from_item_listEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__Z10copy_funcsPP4ItemPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10copy_funcsPP4ItemPK3THD
func F__Z10copy_funcsPP4ItemPK3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11test_if_refP4ItemP10Item_fieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11test_if_refP4ItemP10Item_fieldS0_
func F__Z11test_if_refP4ItemP10Item_fieldS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref
func F__Z18cp_buffer_from_refP3THDP5TABLEP12st_table_ref(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20free_underlaid_joinsP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20free_underlaid_joinsP3THDP13st_select_lex
func F__Z20free_underlaid_joinsP3THDP13st_select_lex(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST17print_leaf_tablesEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST17print_leaf_tablesEP3THDP6String15enum_query_type
func F__ZN10TABLE_LIST17print_leaf_tablesEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex15print_item_listEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex15print_item_listEP3THDP6String15enum_query_type
func F__ZN13st_select_lex15print_item_listEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN13st_select_lex29print_on_duplicate_key_clauseEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13st_select_lex29print_on_duplicate_key_clauseEP3THDP6String15enum_query_type
func F__ZN13st_select_lex29print_on_duplicate_key_clauseEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13st_select_lex11print_hintsEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex11print_hintsEP3THDP6String
func F__ZN13st_select_lex11print_hintsEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL12servers_loadP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12servers_loadP3THDP10TABLE_LIST
func F__ZL12servers_loadP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20drop_server_internalP3THDP21st_lex_server_options github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20drop_server_internalP3THDP21st_lex_server_options
func F__ZL20drop_server_internalP3THDP21st_lex_server_options(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL17set_known_optionsP21st_lex_server_options github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17set_known_optionsP21st_lex_server_options
func F__ZL17set_known_optionsP21st_lex_server_options(m *base.Module, l0 int32) int32

//go:linkname F__ZL16copy_option_listP11st_mem_rootP19st_federated_serverP19engine_option_value github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL16copy_option_listP11st_mem_rootP19st_federated_serverP19engine_option_value
func F__ZL16copy_option_listP11st_mem_rootP19st_federated_serverP19engine_option_value(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL19store_server_fieldsP5TABLEP19st_federated_server github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19store_server_fieldsP5TABLEP19st_federated_server
func F__ZL19store_server_fieldsP5TABLEP19st_federated_server(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String
func F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18view_store_optionsP3THDP10TABLE_LISTP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z18view_store_optionsP3THDP10TABLE_LISTP6String
func F__Z18view_store_optionsP3THDP10TABLE_LISTP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE
func F__Z32mysqld_show_create_db_get_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb
func F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL23get_field_default_valueP3THDP5FieldP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23get_field_default_valueP3THDP5FieldP6Stringb
func F__ZL23get_field_default_valueP3THDP5FieldP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21mysqld_list_processesP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21mysqld_list_processesP3THDb
func F__Z21mysqld_list_processesP3THDb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb
func F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values
func F__Z16get_lookup_valueP3THDP9Item_funcP10TABLE_LISTP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb
func F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL24get_schema_tables_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24get_schema_tables_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_
func F__ZL24get_schema_tables_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values
func F__ZL12make_db_listP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEP22st_lookup_field_values(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_
func F__ZL10find_filesP3THDP13Dynamic_arrayIP25st_mysql_const_lex_stringEPK12Lex_ident_dbPKcPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_
func F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL17store_column_typeP5TABLEP5FieldPK15charset_info_stj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17store_column_typeP5TABLEP5FieldPK15charset_info_stj
func F__ZL17store_column_typeP5TABLEP5FieldPK15charset_info_stj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb
func F__Z17find_schema_tableP3THDPK25st_mysql_const_lex_stringPb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Datetime4zeroEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Datetime4zeroEv
func F__ZN8Datetime4zeroEv(m *base.Module, l0 int32)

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

//go:linkname F__ZN13Binary_string4copyEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13Binary_string4copyEPKcm
func F__ZN13Binary_string4copyEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj
func F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN13Binary_string6shrinkEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string6shrinkEm
func F__ZN13Binary_string6shrinkEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN6String20append_parenthesizedEli github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN6String20append_parenthesizedEli
func F__ZN6String20append_parenthesizedEli(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Binary_string7replaceEjjPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string7replaceEjjPKcj
func F__ZN13Binary_string7replaceEjjPKcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm
func F__ZN13String_copier16well_formed_copyEPK15charset_info_stPcmS2_PKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN6String23append_for_single_quoteEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String23append_for_single_quoteEPKcm
func F__ZN6String23append_for_single_quoteEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK6String5printEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK6String5printEPS_
func F__ZNK6String5printEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK6String21print_with_conversionEPS_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK6String21print_with_conversionEPS_PK15charset_info_st
func F__ZNK6String21print_with_conversionEPS_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL14add_identifierP3THDPcPKcS3_m github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14add_identifierP3THDPcPKcS3_m
func F__ZL14add_identifierP3THDPcPKcS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21filename_to_tablenamePKcPcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21filename_to_tablenamePKcPcmb
func F__Z21filename_to_tablenamePKcPcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20build_table_filenamePcmPKcS1_S1_j github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z20build_table_filenamePcmPKcS1_S1_j
func F__Z20build_table_filenamePcmPKcS1_S1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i
func F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z13write_bin_logP3THDbPKcmb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13write_bin_logP3THDbPKcmb
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28write_bin_log_with_if_existsP3THDbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28write_bin_log_with_if_existsP3THDbbbb
func F__Z28write_bin_log_with_if_existsP3THDbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14mysql_rm_tableP3THDP10TABLE_LISTbbbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14mysql_rm_tableP3THDP10TABLE_LISTbbbb
func F__Z14mysql_rm_tableP3THDP10TABLE_LISTbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_
func F__Z24get_hlindex_keys_by_openP3THDPK25st_mysql_const_lex_stringS3_PKcPjS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc
func F__Z14quick_rm_tableP3THDP10handlertonPK25st_mysql_const_lex_stringS5_jPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZNK17Column_definition17pack_flag_numericEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK17Column_definition17pack_flag_numericEv
func F__ZNK17Column_definition17pack_flag_numericEv(m *base.Module, l0 int32) int32

//go:linkname F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE
func F__Z30promote_first_timestamp_columnP4ListI12Create_fieldE(m *base.Module, l0 int32)

//go:linkname F__ZN17Column_definition18prepare_blob_fieldEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition18prepare_blob_fieldEP3THD
func F__ZN17Column_definition18prepare_blob_fieldEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string
func F__ZL17create_table_implP3THDP16st_ddl_log_stateS2_RK12Lex_ident_dbRK15Lex_ident_tableRK25st_mysql_const_lex_stringSB_SB_14DDL_options_stP14HA_CREATE_INFOP10Alter_infoiPbPP6st_keyPjP34st_mysql_const_unsigned_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32) int32

//go:linkname F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO
func F__ZL21fix_constraints_namesP3THDP4ListI19Virtual_column_infoEPS1_I12Create_fieldEPK14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z12check_engineP3THDPKcS2_P14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12check_engineP3THDPKcS2_P14HA_CREATE_INFO
func F__Z12check_engineP3THDPKcS2_P14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj
func F__Z18mysql_rename_tableP10handlertonPK25st_mysql_const_lex_stringS3_S3_S3_PK34st_mysql_const_unsigned_lex_stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx
func F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL33cleanup_table_after_inplace_alterP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL33cleanup_table_after_inplace_alterP5TABLE
func F__ZL33cleanup_table_after_inplace_alterP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZL25mysql_inplace_alter_tableP3THDP10TABLE_LISTP5TABLES4_P18Alter_inplace_infoP11MDL_requestP16st_ddl_log_stateP20TRIGGER_RENAME_PARAMP15Alter_table_ctxRbRyb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25mysql_inplace_alter_tableP3THDP10TABLE_LISTP5TABLES4_P18Alter_inplace_infoP11MDL_requestP16st_ddl_log_stateP20TRIGGER_RENAME_PARAMP15Alter_table_ctxRbRyb
func F__ZL25mysql_inplace_alter_tableP3THDP10TABLE_LISTP5TABLES4_P18Alter_inplace_infoP11MDL_requestP16st_ddl_log_stateP20TRIGGER_RENAME_PARAMP15Alter_table_ctxRbRyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZL23alter_table_manage_keysP5TABLEiN10Alter_info22enum_enable_or_disableE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23alter_table_manage_keysP5TABLEiN10Alter_info22enum_enable_or_disableE
func F__ZL23alter_table_manage_keysP5TABLEiN10Alter_info22enum_enable_or_disableE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23fk_check_column_changesP3THDPK5TABLEP10Alter_infoP19st_foreign_key_infoPPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23fk_check_column_changesP3THDPK5TABLEP10Alter_infoP19st_foreign_key_infoPPKcb
func F__ZL23fk_check_column_changesP3THDPK5TABLEP10Alter_infoP19st_foreign_key_infoPPKcb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK11Query_arena6strcatERK25st_mysql_const_lex_stringS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11Query_arena6strcatERK25st_mysql_const_lex_stringS2_
func F__ZNK11Query_arena6strcatERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE
func F__Z35fill_checksum_table_metadata_fieldsP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14HA_CREATE_INFO36resolve_to_charset_collation_contextEP3THDRK48Lex_extended_charset_extended_collation_attrs_stS4_RK25Charset_collation_context github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14HA_CREATE_INFO36resolve_to_charset_collation_contextEP3THDRK48Lex_extended_charset_extended_collation_attrs_stS4_RK25Charset_collation_context
func F__ZN14HA_CREATE_INFO36resolve_to_charset_collation_contextEP3THDRK48Lex_extended_charset_extended_collation_attrs_stS4_RK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry
func F__Z27ddl_log_write_execute_entryjjPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23ddl_log_increment_phasej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23ddl_log_increment_phasej
func F__Z23ddl_log_increment_phasej(m *base.Module, l0 int32) int32

//go:linkname F__Z12ddl_log_syncv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12ddl_log_syncv
func F__Z12ddl_log_syncv(m *base.Module)

//go:linkname F__ZL18read_ddl_log_entryjP16st_ddl_log_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL18read_ddl_log_entryjP16st_ddl_log_entry
func F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16ddl_log_completeP16st_ddl_log_state github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ddl_log_completeP16st_ddl_log_state
func F__Z16ddl_log_completeP16st_ddl_log_state(m *base.Module, l0 int32)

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

//go:linkname F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_
func F__Z17ddl_log_drop_viewP16st_ddl_log_statePK25st_mysql_const_lex_stringS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_
func F__Z23ddl_log_delete_tmp_fileP16st_ddl_log_statePK25st_mysql_const_lex_stringS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20TRIGGER_RENAME_PARAM5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20TRIGGER_RENAME_PARAM5resetEv
func F__ZN20TRIGGER_RENAME_PARAM5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_listD2Ev
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_
func F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28mysql_create_or_drop_triggerP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28mysql_create_or_drop_triggerP3THDP10TABLE_LISTb
func F__Z28mysql_create_or_drop_triggerP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb
func F__ZN19Table_triggers_list12find_triggerEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb
func F__ZN19Table_triggers_list12check_n_loadEP3THDPK25st_mysql_const_lex_stringS4_P5TABLEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_
func F__ZN19Table_triggers_list17change_table_nameEP3THDP20TRIGGER_RENAME_PARAMPK25st_mysql_const_lex_stringS6_S6_S6_S6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST
func F__ZN19Table_triggers_list36add_tables_and_routines_for_triggersEP3THDP17Query_tables_listP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty
func F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit9send_dataER4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11select_unit9send_dataER4ListI4ItemE
func F__ZN11select_unit9send_dataER4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11select_unit12write_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11select_unit12write_recordEv
func F__ZN11select_unit12write_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11select_unit13delete_recordEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11select_unit13delete_recordEv
func F__ZN11select_unit13delete_recordEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit8optimizeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18st_select_lex_unit8optimizeEv
func F__ZN18st_select_lex_unit8optimizeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN12multi_updateD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12multi_updateD2Ev
func F__ZN12multi_updateD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z21check_duplicate_namesP3THDR4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21check_duplicate_namesP3THDR4ListI4ItemEb
func F__Z21check_duplicate_namesP3THDR4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb
func F__Z15mysql_make_viewP3THDP11TABLE_SHAREP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Gcalc_function17repeat_expressionEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Gcalc_function17repeat_expressionEj
func F__ZN14Gcalc_function17repeat_expressionEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN14Gcalc_function12alloc_statesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Gcalc_function12alloc_statesEv
func F__ZN14Gcalc_function12alloc_statesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator
func F__ZN14Gcalc_function14check_functionER19Gcalc_scan_iterator(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN23Gcalc_operation_reducer9count_allEP10Gcalc_heap github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN23Gcalc_operation_reducer9count_allEP10Gcalc_heap
func F__ZN23Gcalc_operation_reducer9count_allEP10Gcalc_heap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN23Gcalc_operation_reducer10get_resultEP21Gcalc_result_receiver github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN23Gcalc_operation_reducer10get_resultEP21Gcalc_result_receiver
func F__ZN23Gcalc_operation_reducer10get_resultEP21Gcalc_result_receiver(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listC2ERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listC2ERKS_
func F__ZN14Gcalc_dyn_listC2ERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15gcalc_sub_coordPjiPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15gcalc_sub_coordPjiPKjS1_
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z16gcalc_mul_coord1PjPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16gcalc_mul_coord1PjPKjS1_
func F__Z16gcalc_mul_coord1PjPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN23Gcalc_shape_transporter13int_add_pointEjdd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Gcalc_shape_transporter13int_add_pointEjdd
func F__ZN23Gcalc_shape_transporter13int_add_pointEjdd(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) int32

//go:linkname F__ZN19Gcalc_scan_iterator5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN19Gcalc_scan_iterator5resetEv
func F__ZN19Gcalc_scan_iterator5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Gcalc_scan_iterator16add_intersectionEPNS_5pointES1_PN10Gcalc_heap4InfoE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Gcalc_scan_iterator16add_intersectionEPNS_5pointES1_PN10Gcalc_heap4InfoE
func F__ZN19Gcalc_scan_iterator16add_intersectionEPNS_5pointES1_PN10Gcalc_heap4InfoE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj
func F__Z10strconvertPK15charset_info_stPKcmS1_PcmPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori
func F__Z16open_table_errorP11TABLE_SHARE14open_frm_errori(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m
func F__ZN11TABLE_SHARE26init_from_binary_frm_imageEP3THDbPKhmS3_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm
func F__ZN11TABLE_SHARE30init_from_sql_statement_stringEP3THDbPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb
func F__ZN15Lex_ident_table10check_nameERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db21check_name_with_errorERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z17check_column_nameRK11Lex_cstring github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17check_column_nameRK11Lex_cstring
func F__Z17check_column_nameRK11Lex_cstring(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST8calc_md5EPc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST8calc_md5EPc
func F__ZN10TABLE_LIST8calc_md5EPc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb
func F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10TABLE_LIST17prep_check_optionEP3THDh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17prep_check_optionEP3THDh
func F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST17view_check_optionEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17view_check_optionEP3THDb
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE18verify_constraintsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE18verify_constraintsEb
func F__ZN5TABLE18verify_constraintsEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST
func F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN24Field_iterator_table_ref4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN24Field_iterator_table_ref4nextEv
func F__ZN24Field_iterator_table_ref4nextEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap
func F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE30mark_virtual_columns_for_writeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE30mark_virtual_columns_for_writeEb
func F__ZN5TABLE30mark_virtual_columns_for_writeEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE30mark_columns_needed_for_insertEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5TABLE30mark_columns_needed_for_insertEv
func F__ZN5TABLE30mark_columns_needed_for_insertEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE19restore_blob_valuesEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE19restore_blob_valuesEP6Stringb
func F__ZN5TABLE19restore_blob_valuesEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE21update_default_fieldsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE21update_default_fieldsEb
func F__ZN5TABLE21update_default_fieldsEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv
func F__ZN5TABLE41prepare_triggers_for_insert_stmt_or_eventEv(m *base.Module, l0 int32)

//go:linkname F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD
func F__ZNK5TABLE39validate_default_values_of_unset_fieldsEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b
func F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb
func F__ZNK5TABLE38check_assignability_all_visible_fieldsER4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb
func F__ZN5TABLE30insert_all_rows_into_tmp_tableEP3THDPS_P15TMP_TABLE_PARAMb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10TABLE_LIST14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST14handle_derivedEP3LEXj
func F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST12init_derivedEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST12init_derivedEP3THDb
func F__ZN10TABLE_LIST12init_derivedEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST21change_refs_to_fieldsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10TABLE_LIST21change_refs_to_fieldsEv
func F__ZN10TABLE_LIST21change_refs_to_fieldsEv(m *base.Module, l0 int32)

//go:linkname F__Z14init_sql_allocjP11st_mem_rootjjm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z14init_sql_allocjP11st_mem_rootjjm
func F__Z14init_sql_allocjP11st_mem_rootjjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_
func F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z28double_to_datetime_with_warnP3THDdP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z25int_to_datetime_with_warnP3THDRK15Longlong_hybridP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj
func F__Z17TIME_to_timestampP3THDPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_
func F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6UniqueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6UniqueD2Ev
func F__ZN6UniqueD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6Unique5flushEv
func F__ZN6Unique5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler
func F__Z15build_frm_imageP3THDRK25st_mysql_const_lex_stringP14HA_CREATE_INFOR4ListI12Create_fieldEjP6st_keyP7handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN14partition_info14vers_init_infoEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN14partition_info14vers_init_infoEP3THD
func F__ZN14partition_info14vers_init_infoEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16add_column_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14partition_info16add_column_valueEP3THD
func F__ZN14partition_info16add_column_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info16init_column_partEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info16init_column_partEP3THD
func F__ZN14partition_info16init_column_partEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL23increment_count_by_namePKcmS0_P7st_hashP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23increment_count_by_namePKcmS0_P7st_hashP3THD
func F__ZL23increment_count_by_namePKcmS0_P7st_hashP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10Alter_infoC2ERKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Alter_infoC2ERKS_P11st_mem_root
func F__ZN10Alter_infoC2ERKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Alter_info32apply_statistics_deletes_renamesEP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Alter_info32apply_statistics_deletes_renamesEP3THDP5TABLE
func F__ZN10Alter_info32apply_statistics_deletes_renamesEP3THDP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN15Alter_table_ctxC2EP3THDP10TABLE_LISTjPK25st_mysql_const_lex_stringS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15Alter_table_ctxC2EP3THDP10TABLE_LISTjPK25st_mysql_const_lex_stringS6_
func F__ZN15Alter_table_ctxC2EP3THDP10TABLE_LISTjPK25st_mysql_const_lex_stringS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_
func F__ZL19assign_fixed_stringP11st_mem_rootPK15charset_info_stmP6StringPKS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string
func F__Z30sql_mode_string_representationP3THDyP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN11MHNSW_ShareC2EP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11MHNSW_ShareC2EP5TABLE
func F__ZN11MHNSW_ShareC2EP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11FVectorNode18alloc_neighborhoodEh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11FVectorNode18alloc_neighborhoodEh
func F__ZN11FVectorNode18alloc_neighborhoodEh(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100IiEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IdEERS3_T_(m *base.Module, l0 int32, l1 float64) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE25__put_num_integer_promoteB8ne200100IsEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IxEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IxEERS3_T_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE9__put_numB8ne200100IxEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEEaSEOS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv
func F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18ut_print_timestampP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ut_print_timestampP8_IO_FILE
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32)

//go:linkname F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc
func F__Z13ut_print_nameP8_IO_FILEPK5trx_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12ut_copy_fileP8_IO_FILES0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12ut_copy_fileP8_IO_FILES0_
func F__Z12ut_copy_fileP8_IO_FILES0_(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z10rbt_insertP8ib_rbt_tPKvS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_insertP8ib_rbt_tPKvS2_
func F__Z10rbt_insertP8ib_rbt_tPKvS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t
func F__Z15rbt_remove_nodeP8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5tpool10task_groupC2Ejb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5tpool10task_groupC2Ejb
func F__ZN5tpool10task_groupC2Ejb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5tpool13waitable_task7disableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5tpool13waitable_task7disableEv
func F__ZN5tpool13waitable_task7disableEv(m *base.Module)

//go:linkname F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv
func F__ZN5tpool19thread_pool_generic27maybe_wake_or_create_threadEv(m *base.Module, l0 int32)

//go:linkname F__ZN5tpool19thread_pool_generic10add_threadEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5tpool19thread_pool_generic10add_threadEv
func F__ZN5tpool19thread_pool_generic10add_threadEv(m *base.Module, l0 int32)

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

//go:linkname F__ZN10Tablespace8shutdownEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Tablespace8shutdownEv
func F__ZN10Tablespace8shutdownEv(m *base.Module, l0 int32)

//go:linkname F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL17flst_add_to_emptyP11buf_block_ttS0_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17flst_add_to_emptyP11buf_block_ttS0_tP5mtr_t
func F__ZL17flst_add_to_emptyP11buf_block_ttS0_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL20lock_prdt_consistentP9lock_prdtS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20lock_prdt_consistentP9lock_prdtS0_m
func F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb
func F__ZL22lock_prdt_add_to_queuejPK11buf_block_tP12dict_index_tP5trx_tP9lock_prdtb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z23eval_node_alloc_val_bufPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23eval_node_alloc_val_bufPvm
func F__Z23eval_node_alloc_val_bufPvm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8eval_cmpP11func_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8eval_cmpP11func_node_t
func F__Z8eval_cmpP11func_node_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20sym_tab_free_privateP9sym_tab_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20sym_tab_free_privateP9sym_tab_t
func F__Z20sym_tab_free_privateP9sym_tab_t(m *base.Module, l0 int32)

//go:linkname F__Z18sym_tab_rebind_litP10sym_node_tPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18sym_tab_rebind_litP10sym_node_tPKvm
func F__Z18sym_tab_rebind_litP10sym_node_tPKvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL19buf_buddy_alloc_zipm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19buf_buddy_alloc_zipm
func F__ZL19buf_buddy_alloc_zipm(m *base.Module, l0 int32) int32

//go:linkname F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD
func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z21buf_read_ahead_linear9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21buf_read_ahead_linear9page_id_t
func F__Z21buf_read_ahead_linear9page_id_t(m *base.Module, l0 int64)

//go:linkname F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t
func F__Z21trx_undo_get_prev_recRP11buf_block_ttjtbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN14UndorecApplierD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14UndorecApplierD2Ev
func F__ZN14UndorecApplierD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL21trx_undo_truncate_endR10trx_undo_tR5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21trx_undo_truncate_endR10trx_undo_tR5mtr_t
func F__ZL21trx_undo_truncate_endR10trx_undo_tR5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21log_tmp_block_encryptPKhmPhyb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21log_tmp_block_encryptPKhmPhyb
func F__Z21log_tmp_block_encryptPKhmPhyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_posix_fadvise github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_posix_fadvise
func F_posix_fadvise(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb
func F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc
func F__Z13fts_parse_sqlP11fts_table_tP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12fts_eval_sqlP5trx_tP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12fts_eval_sqlP5trx_tP10que_fork_t
func F__Z12fts_eval_sqlP5trx_tP10que_fork_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t
func F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z19dict_stats_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19dict_stats_shutdownv
func F__Z19dict_stats_shutdownv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9dict_bootv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z9dict_bootv
func F__Z9dict_bootv(m *base.Module) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t21drop_table_statisticsERK12table_name_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t21drop_table_statisticsERK12table_name_t
func F__ZN5trx_t21drop_table_statisticsERK12table_name_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE
func F__ZN5trx_t6commitERNSt3__26vectorI13pfs_os_file_tNS0_9allocatorIS2_EEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z28row_mysql_store_true_var_lenPhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z28row_mysql_store_true_var_lenPhmm
func F__Z28row_mysql_store_true_var_lenPhmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27row_mysql_read_true_varcharPmPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27row_mysql_read_true_varcharPmPKhm
func F__Z27row_mysql_read_true_varcharPmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm
func F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t
func F__Z26row_create_table_for_mysqlP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj
func F__Z26row_create_index_for_mysqlP12dict_index_tP5trx_tPKm16fil_encryption_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi
func F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t
func F__Z20rtr_update_mbr_fieldP9btr_cur_tPtS0_PhP7rtr_mbrS2_P5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t
func F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm
func F__Z25row_ins_clust_index_entryP12dict_index_tP8dtuple_tP9que_thr_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23row_ins_sec_index_entryP12dict_index_tP8dtuple_tP9que_thr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z23row_ins_sec_index_entryP12dict_index_tP8dtuple_tP9que_thr_tb
func F__Z23row_ins_sec_index_entryP12dict_index_tP8dtuple_tP9que_thr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z37dict_create_add_foreign_to_dictionaryPKcPK14dict_foreign_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z37dict_create_add_foreign_to_dictionaryPKcPK14dict_foreign_tP5trx_t
func F__Z37dict_create_add_foreign_to_dictionaryPKcPK14dict_foreign_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t
func F__ZL27row_undo_ins_remove_sec_low14btr_latch_modeP12dict_index_tP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL29row_undo_ins_remove_clust_recP11undo_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL29row_undo_ins_remove_clust_recP11undo_node_t
func F__ZL29row_undo_ins_remove_clust_recP11undo_node_t(m *base.Module, l0 int32) int32

//go:linkname F__Z12row_undo_modP11undo_node_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12row_undo_modP11undo_node_tP9que_thr_t
func F__Z12row_undo_modP11undo_node_tP9que_thr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29row_undo_search_clust_to_pcurP11undo_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z29row_undo_search_clust_to_pcurP11undo_node_t
func F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc
func F__ZN2ib6loggerlsILm15EEERS0_RAT__Kc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5trx_t15rollback_finishEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t15rollback_finishEv
func F__ZN5trx_t15rollback_finishEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22trx_rollback_for_mysqlP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z22trx_rollback_for_mysqlP5trx_t
func F__Z22trx_rollback_for_mysqlP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_
func F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z22fts_optimize_add_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z22fts_optimize_add_tableP12dict_table_t
func F__Z22fts_optimize_add_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_optimize_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21fts_optimize_shutdownv
func F__Z21fts_optimize_shutdownv(m *base.Module)

//go:linkname F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t
func F__Z21fts_drop_index_tablesP5trx_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14fts_drop_tableP5trx_tPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14fts_drop_tableP5trx_tPKcb
func F__ZL14fts_drop_tableP5trx_tPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb
func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15fts_lock_tablesP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15fts_lock_tablesP5trx_tRK12dict_table_t
func F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb
func F__Z24fts_create_common_tablesP5trx_tP12dict_table_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t
func F__ZL23fts_cmp_set_sync_doc_idPK12dict_table_tyPyP5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__Z14fts_init_indexP12dict_table_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14fts_init_indexP12dict_table_tb
func F__Z14fts_init_indexP12dict_table_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10fts_commitP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10fts_commitP5trx_t
func F__Z10fts_commitP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t
func F__Z21fts_add_doc_id_columnP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5fts_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5fts_tD2Ev
func F__ZN5fts_tD2Ev(m *base.Module, l0 int32)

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

//go:linkname F__ZN8PageBulkD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN8PageBulkD2Ev
func F__ZN8PageBulkD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7BtrBulk6insertEP8dtuple_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7BtrBulk6insertEP8dtuple_tm
func F__ZN7BtrBulk6insertEP8dtuple_tm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m
func F__Z18row_merge_read_recPhPA65536_hPKhPK12dict_index_tRK13pfs_os_file_tPmPS3_PtS_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_
func F__ZL21row_merge_heap_createPK12dict_index_tPPA65536_hPPtS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m
func F__ZL21row_merge_blocks_copyPK12dict_index_tPK12merge_file_tPhPmPS2_P16ut_stage_alter_tS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN16row_merge_bulk_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16row_merge_bulk_tD2Ev
func F__ZN16row_merge_bulk_tD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN5trx_t21bulk_insert_apply_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5trx_t21bulk_insert_apply_lowEv
func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL30mach_read_next_much_compressedPPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL30mach_read_next_much_compressedPPKh
func F__ZL30mach_read_next_much_compressedPPKh(m *base.Module, l0 int32) int64

//go:linkname F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t
func F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t
func F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy
func F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t
func F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb
func F__Z20trx_undo_read_v_colsPK12dict_table_tPKhP8dtuple_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t
func F__Z29btr_cur_update_alloc_zip_funcP14page_zip_des_tP10page_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t
func F__Z24btr_cur_upd_rec_in_placePhPK12dict_index_tPKtPK5upd_tP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t
func F__ZL19btr_cur_upd_rec_sysP11buf_block_tPhP12dict_index_tPKtPK5trx_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32

//go:linkname F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t
func F__ZL37btr_cur_set_ownership_of_extern_fieldP11buf_block_tPhP12dict_index_tPKtmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t
func F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t
func F__Z19btr_rec_set_deletedILb1EEvP11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30btr_cur_del_mark_set_clust_recP11buf_block_tPhP12dict_index_tPKtP9que_thr_tPK8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30btr_cur_del_mark_set_clust_recP11buf_block_tPhP12dict_index_tPKtP9que_thr_tPK8dtuple_tP5mtr_t
func F__Z30btr_cur_del_mark_set_clust_recP11buf_block_tPhP12dict_index_tPKtP9que_thr_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN13btr_est_cur_t14search_on_pageEmmb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13btr_est_cur_t14search_on_pageEmmb
func F__ZN13btr_est_cur_t14search_on_pageEmmb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op
func F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm
func F__Z39btr_copy_externally_stored_field_prefixPhmmPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t
func F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t
func F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t
func F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh
func F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t
func F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm
func F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL17row_upd_store_rowP10upd_node_tP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17row_upd_store_rowP10upd_node_tP3THDP5TABLE
func F__ZL17row_upd_store_rowP10upd_node_tP3THDP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL36row_upd_check_references_constraintsP10upd_node_tP10btr_pcur_tP12dict_table_tP12dict_index_tPtP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL36row_upd_check_references_constraintsP10upd_node_tP10btr_pcur_tP12dict_table_tP12dict_index_tPtP9que_thr_tP5mtr_t
func F__ZL36row_upd_check_references_constraintsP10upd_node_tP10btr_pcur_tP12dict_table_tP12dict_index_tPtP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL17row_upd_clust_recmP10upd_node_tP12dict_index_tPtPP16mem_block_info_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL17row_upd_clust_recmP10upd_node_tP12dict_index_tPtPP16mem_block_info_tP9que_thr_tP5mtr_t
func F__ZL17row_upd_clust_recmP10upd_node_tP12dict_index_tPtPP16mem_block_info_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_
func F__Z23pars_info_bind_functionP11pars_info_tPKcPFmPvS3_ES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z17pars_info_bind_idP11pars_info_tPKcS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17pars_info_bind_idP11pars_info_tPKcS2_
func F__Z17pars_info_bind_idP11pars_info_tPKcS2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t
func F__ZL19dict_stats_exec_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t
func F__Z26dict_stats_save_index_statP12dict_index_txPKcyPyS2_P5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIPKcP12dict_index_tEENS_19__map_value_compareIS3_S6_17ut_strcmp_functorLb1EEE12ut_allocatorIS6_Lb1EEE7destroyEPNS_11__tree_nodeIS6_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15my_error_innodb7dberr_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z15my_error_innodb7dberr_tPKcm
func F__Z15my_error_innodb7dberr_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL14mem_heap_allocP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14mem_heap_allocP16mem_block_info_tm
func F__ZL14mem_heap_allocP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb
func F__ZL25innodb_insert_sys_columnsymPKcmmmmP5trx_tb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t
func F__ZL24innobase_add_one_virtualPK12dict_table_tPKcP12dict_v_col_tP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12dict_index_t19clear_instant_alterEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_index_t19clear_instant_alterEv
func F__ZN12dict_index_t19clear_instant_alterEv(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t12init_instantERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12dict_table_t12init_instantERKS_
func F__ZN12dict_table_t12init_instantERKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm
func F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb
func F__ZL19page_cur_dtuple_cmpRK8dtuple_tPKhRK12dict_index_tPtmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info
func F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t
func F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_
func F__ZN2ib6loggerlsI8dtuple_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24que_graph_free_recursivePv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24que_graph_free_recursivePv
func F__Z24que_graph_free_recursivePv(m *base.Module, l0 int32)

//go:linkname F__Z15que_run_threadsP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15que_run_threadsP9que_thr_t
func F__Z15que_run_threadsP9que_thr_t(m *base.Module, l0 int32)

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t
func F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t
func F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t
func F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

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

//go:linkname F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb
func F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE
func F__Z14ut_list_removeI12ut_list_baseI9ib_lock_tMS1_12ut_list_nodeIS1_EEEvRT_PNS6_9elem_typeE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25lock_move_reorganize_pagePK11buf_block_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25lock_move_reorganize_pagePK11buf_block_tPKh
func F__Z25lock_move_reorganize_pagePK11buf_block_tPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb
func F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32)

//go:linkname F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t
func F__Z10lock_tableP12dict_table_tPKS0_9lock_modeP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb
func F__Z18lock_table_for_trxP12dict_table_tP5trx_t9lock_modeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19lock_table_childrenP12dict_table_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19lock_table_childrenP12dict_table_tP5trx_t
func F__Z19lock_table_childrenP12dict_table_tP5trx_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb
func F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18lock_table_dequeueP9ib_lock_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL18lock_table_dequeueP9ib_lock_tb
func F__ZL18lock_table_dequeueP9ib_lock_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10lock_sys_t7wr_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10lock_sys_t7wr_lockEv
func F__ZN10lock_sys_t7wr_lockEv(m *base.Module)

//go:linkname F__Z34lock_trx_print_wait_and_mvcc_stateP8_IO_FILEPK5trx_t11my_hrtime_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z34lock_trx_print_wait_and_mvcc_stateP8_IO_FILEPK5trx_t11my_hrtime_t
func F__Z34lock_trx_print_wait_and_mvcc_stateP8_IO_FILEPK5trx_t11my_hrtime_t(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t
func F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t
func F__Z36lock_clust_rec_modify_check_and_lockPK11buf_block_tPKhP12dict_index_tPKtP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t
func F__Z34lock_sec_rec_modify_check_and_lockmP11buf_block_tPKhP12dict_index_tP9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20lock_table_has_locksP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20lock_table_has_locksP12dict_table_t
func F__Z20lock_table_has_locksP12dict_table_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN8DeadlockL5printEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8DeadlockL5printEPKc
func F__ZN8DeadlockL5printEPKc(m *base.Module, l0 int32)

//go:linkname F__ZN8DeadlockL5printERK9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8DeadlockL5printERK9ib_lock_t
func F__ZN8DeadlockL5printERK9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F_ungetc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ungetc
func F_ungetc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm
func F__ZN12dict_table_t6createERKN3st_4spanIKcEEP11fil_space_tmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z19dict_mem_table_freeP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19dict_mem_table_freeP12dict_table_t
func F__Z19dict_mem_table_freeP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm
func F__Z24dict_mem_table_add_v_colP12dict_table_tP16mem_block_info_tPKcmmmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z21dict_mem_index_createP12dict_table_tPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21dict_mem_index_createP12dict_table_tPKcmm
func F__Z21dict_mem_index_createP12dict_table_tPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv
func F__ZN14dict_foreign_t29foreign_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv
func F__ZN14dict_foreign_t32referenced_table_name_lookup_setEv(m *base.Module, l0 int32)

//go:linkname F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t
func F__Z36dict_mem_table_fill_foreign_vcol_setP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z20btr_search_lazy_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20btr_search_lazy_freeP12dict_index_t
func F__Z20btr_search_lazy_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea16disable_and_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN7btr_sea16disable_and_lockEv
func F__ZN7btr_sea16disable_and_lockEv(m *base.Module) int32

//go:linkname F__ZN7btr_sea6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7btr_sea6unlockEv
func F__ZN7btr_sea6unlockEv(m *base.Module)

//go:linkname F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t
func F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb1EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj
func F__ZL8rec_foldILb0EEjPKhRK12dict_index_tj(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t
func F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z32btr_search_update_hash_on_deleteP9btr_cur_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_search_update_hash_on_deleteP9btr_cur_t
func F__Z32btr_search_update_hash_on_deleteP9btr_cur_t(m *base.Module, l0 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb
func F__Z13btr_page_freeP12dict_index_tP11buf_block_tP5mtr_tbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t
func F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12dict_index_t5clearEP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN12dict_index_t5clearEP9que_thr_t
func F__ZN12dict_index_t5clearEP9que_thr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t
func F__Z24btr_drop_temporary_tableP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t
func F__Z15btr_set_instantP11buf_block_tRK12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15fsp_page_createP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15fsp_page_createP11fil_space_tjP5mtr_t
func F__Z15fsp_page_createP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t
func F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL19fsp_alloc_free_pageP11fil_space_tjP5mtr_tS2_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19fsp_alloc_free_pageP11fil_space_tjP5mtr_tS2_P7dberr_t
func F__ZL19fsp_alloc_free_pageP11fil_space_tjP5mtr_tS2_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t
func F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t
func F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t
func F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t
func F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t
func F__ZL19fseg_fill_free_listPKhP11buf_block_tP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL22fseg_alloc_free_extentPKhP11buf_block_tPS2_P11fil_space_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL22fseg_alloc_free_extentPKhP11buf_block_tPS2_P11fil_space_tP5mtr_tP7dberr_t
func F__ZL22fseg_alloc_free_extentPKhP11buf_block_tPS2_P11fil_space_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb
func F__ZL18fseg_free_page_lowP11fil_space_tPhP11buf_block_tP5mtr_tjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t
func F__ZL15fsp_free_extentP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableIyNS_4hashIyEENS_8equal_toIyEENS_9allocatorIyEEE25__emplace_unique_key_argsIyJyEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIyPvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z30fsp_system_tablespace_truncateb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z30fsp_system_tablespace_truncateb
func F__Z30fsp_system_tablespace_truncateb(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeIybEENS_22__unordered_map_hasherIyS2_NS_4hashIyEENS_8equal_toIyEELb1EEENS_21__unordered_map_equalIyS2_S7_S5_Lb1EEENS_9allocatorIS2_EEE25__emplace_unique_key_argsIyJRyRKbEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS2_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t
func F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m *base.Module, l0 int32) int32

//go:linkname F__Z24fil_crypt_set_thread_cntj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24fil_crypt_set_thread_cntj
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32)

//go:linkname F__ZL25fil_crypt_read_crypt_dataP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL25fil_crypt_read_crypt_dataP11fil_space_t
func F__ZL25fil_crypt_read_crypt_dataP11fil_space_t(m *base.Module, l0 int32)

//go:linkname F__Z16crc32_pread_pageiPhjm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16crc32_pread_pageiPhjm
func F__Z16crc32_pread_pageiPhjm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data
func F__Z30fsp_binlog_extract_header_pagePKhP18binlog_header_data(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19binlog_chunk_reader7releaseEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN19binlog_chunk_reader7releaseEb
func F__ZN19binlog_chunk_reader7releaseEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN19binlog_chunk_reader18fetch_current_pageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader18fetch_current_pageEv
func F__ZN19binlog_chunk_reader18fetch_current_pageEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE
func F__ZN19binlog_chunk_reader11restore_posEPNS_14saved_positionE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15binlog_recovery13open_cur_fileEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15binlog_recovery13open_cur_fileEv
func F__ZN15binlog_recovery13open_cur_fileEv(m *base.Module) int32

//go:linkname F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t
func F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j
func F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t
func F__ZN10recv_sys_t7recoverE9page_id_tP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh
func F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm
func F__ZN10recv_sys_t10parse_tailILb0ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11fil_space_t13set_corruptedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK11fil_space_t13set_corruptedEv
func F__ZNK11fil_space_t13set_corruptedEv(m *base.Module, l0 int32) int32

//go:linkname F__ZL18fil_node_open_fileP10fil_node_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18fil_node_open_fileP10fil_node_tPKhb
func F__ZL18fil_node_open_fileP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL22fil_node_open_file_lowP10fil_node_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22fil_node_open_file_lowP10fil_node_tPKhb
func F__ZL22fil_node_open_file_lowP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z16fil_space_extendP11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16fil_space_extendP11fil_space_tj
func F__Z16fil_space_extendP11fil_space_tj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t10read_page0EPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11fil_space_t10read_page0EPKhb
func F__ZN11fil_space_t10read_page0EPKhb(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t3getEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t3getEj
func F__ZN11fil_space_t3getEj(m *base.Module, l0 int32) int32

//go:linkname F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb
func F__Z21fil_make_filepath_lowPKcRKN3st_4spanIS_EE12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21fil_delete_tablespacej github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21fil_delete_tablespacej
func F__Z21fil_delete_tablespacej(m *base.Module, l0 int32) int32

//go:linkname F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb
func F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_
func F__ZN2ib6loggerlsINS_3hexEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z14os_file_statusPKcPbP14os_file_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z14os_file_statusPKcPbP14os_file_type_t
func F__Z14os_file_statusPKcPbP14os_file_type_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22os_file_get_last_errorbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22os_file_get_last_errorbb
func F__Z22os_file_get_last_errorbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29os_file_delete_if_exists_funcPKcPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z29os_file_delete_if_exists_funcPKcPb
func F__Z29os_file_delete_if_exists_funcPKcPb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_write_funcRK9IORequestPKciPKvym github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18os_file_write_funcRK9IORequestPKciPKvym
func F__Z18os_file_write_funcRK9IORequestPKciPKvym(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em
func F__ZN5tpool5cacheINS_5aiocbELb1EEC2Em(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev
func F__ZN5tpool5cacheINS_5aiocbELb1EED2Ev(m *base.Module, l0 int32)

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__Z34os_aio_wait_until_no_pending_readsb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34os_aio_wait_until_no_pending_readsb
func F__Z34os_aio_wait_until_no_pending_readsb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t19page_cleaner_wakeupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t19page_cleaner_wakeupEb
func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t8LRU_warnEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t8LRU_warnEv
func F__ZN10buf_pool_t8LRU_warnEv(m *base.Module)

//go:linkname F__Z20buf_flush_sync_batchyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20buf_flush_sync_batchyb
func F__Z20buf_flush_sync_batchyb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZNK15mtr_memo_slot_t7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK15mtr_memo_slot_t7releaseEv
func F__ZNK15mtr_memo_slot_t7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEj
func F__ZN5mtr_t12x_lock_spaceEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t4initEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t4initEP11buf_block_t
func F__ZN5mtr_t4initEP11buf_block_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t4freeERK11fil_space_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN5mtr_t4freeERK11fil_space_tj
func F__ZN5mtr_t4freeERK11fil_space_tj(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb
func F__Z26btr_pcur_move_to_next_pageP10btr_pcur_tP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t
func F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t
func F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16mem_heap_strduplP16mem_block_info_tPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16mem_heap_strduplP16mem_block_info_tPKcm
func F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20dict_load_column_lowP12dict_table_tjP16mem_block_info_tP10dict_col_tPyPPKcPKhP5mtr_tPm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20dict_load_column_lowP12dict_table_tjP16mem_block_info_tP10dict_col_tPyPPKcPKhP5mtr_tPm
func F__ZL20dict_load_column_lowP12dict_table_tjP16mem_block_info_tP10dict_col_tPyPPKcPKhP5mtr_tPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh
func F__ZL21dict_load_virtual_lowP12dict_table_tbPP10dict_col_tPyPmS5_PKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE
func F__Z18dict_load_foreignsR5mtr_tPKcPS2_yb17dict_err_ignore_tRNSt3__25dequeIS2_12ut_allocatorIS2_Lb1EEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK10dict_col_t4nameERK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10dict_col_t4nameERK12dict_table_t
func F__ZNK10dict_col_t4nameERK12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t
func F__Z30dict_table_get_all_fts_indexesPK12dict_table_tP11ib_vector_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z11mdl_releaseP3THDP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z11mdl_releaseP3THDP10MDL_ticket
func F__Z11mdl_releaseP3THDP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE
func F__ZNK10dict_sys_t10find_tableERKN3st_4spanIKcEE(m *base.Module, l0 int32) int32

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket
func F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_stats4openEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10dict_stats4openEP3THD
func F__ZN10dict_stats4openEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t
func F__Z29dict_table_add_system_columnsP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12dict_table_t12add_to_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12dict_table_t12add_to_cacheEv
func F__ZN12dict_table_t12add_to_cacheEv(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb
func F__ZNK12dict_table_t17rename_tablespaceEN3st_4spanIKcEEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb
func F__Z26dict_table_rename_in_cacheP12dict_table_tN3st_4spanIKcEEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string
func F__Z25dict_col_name_is_reservedRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb
func F__Z18dict_index_add_colP12dict_index_tPK12dict_table_tP10dict_col_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t
func F__Z30dict_foreign_remove_from_cacheP14dict_foreign_t(m *base.Module, l0 int32)

//go:linkname F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_
func F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm
func F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12dict_fs2utf8PKcPcmS1_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z12dict_fs2utf8PKcPcmS1_m
func F__Z12dict_fs2utf8PKcPcmS1_m(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z20row_log_table_get_pkPKhP12dict_index_tPKtPhPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20row_log_table_get_pkPKhP12dict_index_tPKtPhPP16mem_block_info_t
func F__Z20row_log_table_get_pkPKhP12dict_index_tPKtPhPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24row_log_table_close_funcP12dict_index_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL24row_log_table_close_funcP12dict_index_tmm
func F__ZL24row_log_table_close_funcP12dict_index_tmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL17row_log_table_lowPKhP12dict_index_tPKtbPK8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17row_log_table_lowPKhP12dict_index_tPKtbPK8dtuple_t
func F__ZL17row_log_table_lowPKhP12dict_index_tPKtbPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL17row_log_online_opP12dict_index_tPK8dtuple_tP5trx_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17row_log_online_opP12dict_index_tPK8dtuple_tP5trx_ty
func F__ZL17row_log_online_opP12dict_index_tPK8dtuple_tP5trx_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZL37row_log_mark_other_online_index_abortP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL37row_log_mark_other_online_index_abortP12dict_table_t
func F__ZL37row_log_mark_other_online_index_abortP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t
func F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t
func F__Z27rec_get_converted_size_tempILb0EEmPK12dict_index_tPK8dfield_tmPm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t
func F__Z26rec_convert_dtuple_to_tempILb0EEvPhPK12dict_index_tPK8dfield_tm17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z12rec_validatePKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12rec_validatePKhPKt
func F__Z12rec_validatePKhPKt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13rec_print_newP8_IO_FILEPKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13rec_print_newP8_IO_FILEPKhPKt
func F__Z13rec_print_newP8_IO_FILEPKhPKt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt
func F__Z9rec_printRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEEPKhmPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print
func F__ZlsRNSt3__213basic_ostreamIcNS_11char_traitsIcEEEERK15rec_index_print(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t
func F__Z17page_zip_compressP11buf_block_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIy15page_zip_stat_tEEPvEELb1EE8allocateEmPKS6_jbb(m *base.Module) int32

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEPPhLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEPPhLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyERNS_6__lessIvvEEPPhLb0EEEvT1_S7_T0_NS_15iterator_traitsIS7_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL18page_zip_apply_logPKhmPPhmmmmP12dict_index_tPt github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18page_zip_apply_logPKhmPPhmmmmP12dict_index_tPt
func F__ZL18page_zip_apply_logPKhmPPhmmmmP12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F__ZN10buf_pool_t8allocateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10buf_pool_t8allocateEv
func F__ZN10buf_pool_t8allocateEv(m *base.Module) int32

//go:linkname F__ZN10buf_pool_t14scratch_buffer7reserveEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10buf_pool_t14scratch_buffer7reserveEv
func F__ZN10buf_pool_t14scratch_buffer7reserveEv(m *base.Module) int32

//go:linkname F__Z13buf_page_freeP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z13buf_page_freeP11fil_space_tjP5mtr_t
func F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z16buf_page_get_zip9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z16buf_page_get_zip9page_id_t
func F__Z16buf_page_get_zip9page_id_t(m *base.Module, l0 int64) int32

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsItEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN2ib6loggerlsItEERS0_RKT_
func F__ZN2ib6loggerlsItEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE
func F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t
func F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z16buf_page_try_get9page_id_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z16buf_page_try_get9page_id_tP5mtr_t
func F__Z16buf_page_try_get9page_id_tP5mtr_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t
func F__ZN10buf_pool_t8get_infoEP15buf_pool_info_t(m *base.Module, l0 int32)

//go:linkname F__ZN9range_set16add_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9range_set16add_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj
func F__ZN9range_set16add_within_rangeENSt3__221__tree_const_iteratorI7range_tPNS0_11__tree_nodeIS2_PvEElEEj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_add_blockP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17buf_LRU_add_blockP10buf_page_tb
func F__Z17buf_LRU_add_blockP10buf_page_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t
func F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18mem_heap_add_blockP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z18mem_heap_add_blockP16mem_block_info_tm
func F__Z18mem_heap_add_blockP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17group_commit_lock7acquireEyPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17group_commit_lock7acquireEyPK19completion_callback
func F__ZN17group_commit_lock7acquireEyPK19completion_callback(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN5log_t6attachE10log_file_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5log_t6attachE10log_file_ty
func F__ZN5log_t6attachE10log_file_ty(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__Z11log_get_lsnv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11log_get_lsnv
func F__Z11log_get_lsnv(m *base.Module) int64

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__ZL18log_resize_acquirev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18log_resize_acquirev
func F__ZL18log_resize_acquirev(m *base.Module)

//go:linkname F__Z24log_buffer_flush_to_diskb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24log_buffer_flush_to_diskb
func F__Z24log_buffer_flush_to_diskb(m *base.Module, l0 int32)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__ZN10dict_sys_t4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t4lockEv
func F__ZN10dict_sys_t4lockEv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9trx_sys_t18recovery_prune_lowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9trx_sys_t18recovery_prune_lowEv
func F__ZN9trx_sys_t18recovery_prune_lowEv(m *base.Module) int32

//go:linkname F__ZN12recovery_mdlD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12recovery_mdlD2Ev
func F__ZN12recovery_mdlD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t13release_locksEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t13release_locksEv
func F__ZN5trx_t13release_locksEv(m *base.Module, l0 int32)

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

//go:linkname F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm
func F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z31trx_start_if_not_started_xa_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31trx_start_if_not_started_xa_lowP5trx_tb
func F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_
func F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18trx_get_trx_by_xidPK5xid_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18trx_get_trx_by_xidPK5xid_t
func F__Z18trx_get_trx_by_xidPK5xid_t(m *base.Module, l0 int32) int32

//go:linkname F__Z22trx_start_internal_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z22trx_start_internal_lowP5trx_tb
func F__Z22trx_start_internal_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_ast_string_createPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21fts_ast_string_createPKhm
func F__Z21fts_ast_string_createPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19fts0b_create_bufferP8_IO_FILEiPv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19fts0b_create_bufferP8_IO_FILEiPv
func F__Z19fts0b_create_bufferP8_IO_FILEiPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm
func F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z11current_trxv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11current_trxv
func F__Z11current_trxv(m *base.Module) int32

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21innobase_convert_namePcmPKcmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21innobase_convert_namePcmPKcmP3THD
func F__Z21innobase_convert_namePcmPKcmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18trx_is_interruptedPK5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18trx_is_interruptedPK5trx_t
func F__Z18trx_is_interruptedPK5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__Z20normalize_table_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20normalize_table_namePcmPKc
func F__Z20normalize_table_namePcmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm
func F__ZL25innobase_vcol_build_templPK5TABLEP12dict_index_tP5FieldPK10dict_col_tP17mysql_row_templ_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t
func F__ZN11ha_innobase6createEPKcP5TABLEP14HA_CREATE_INFObP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase8info_lowEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase8info_lowEjb
func F__ZN11ha_innobase8info_lowEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase19change_active_indexEj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11ha_innobase19change_active_indexEj
func F__ZN11ha_innobase19change_active_indexEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function
func F__ZN11ha_innobase10index_readEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11ha_innobase13general_fetchEPhjj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11ha_innobase13general_fetchEPhjj
func F__ZN11ha_innobase13general_fetchEPhjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t
func F__Z21innodb_base_col_setupP12dict_table_tPK5FieldP12dict_v_col_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t
func F__Z17dict_table_lookup25st_mysql_const_lex_stringS_PP12dict_table_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z
func F__Z15ib_foreign_warnP5trx_t7dberr_tPKcS3_z(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_
func F__ZNSt3__23setIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE6insertB8ne200100INS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEEEvT_SE_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE25__emplace_unique_key_argsIS2_JRKS2_EEENS_4pairINS_15__tree_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL24foreign_push_index_errorP5trx_tPKcS2_S2_PS2_7fkerr_tmP12dict_index_tP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL24foreign_push_index_errorP5trx_tPKcS2_S2_PS2_7fkerr_tmP12dict_index_tP12dict_table_t
func F__ZL24foreign_push_index_errorP5trx_tPKcS2_S2_PS2_7fkerr_tmP12dict_index_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F__ZN21dict_foreign_set_freeD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21dict_foreign_set_freeD2Ev
func F__ZN21dict_foreign_set_freeD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z12create_indexP5trx_tPK5TABLERK22ha_table_option_structP12dict_table_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12create_indexP5trx_tPK5TABLERK22ha_table_option_structP12dict_table_tj
func F__Z12create_indexP5trx_tPK5TABLERK22ha_table_option_structP12dict_table_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb
func F__ZNK19create_table_info_t22row_size_is_acceptableERK12dict_index_tb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command
func F__ZL27delete_table_check_foreignsRK12dict_table_t16enum_sql_command(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_
func F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIP12dict_table_t20trx_mod_table_time_tEEPvEELb1EE8allocateEmPKS8_jbb(m *base.Module) int32

//go:linkname F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t
func F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z24innodb_decryption_failedP3THDP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24innodb_decryption_failedP3THDP12dict_table_t
func F__Z24innodb_decryption_failedP3THDP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8feedbackL11send_reportEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8feedbackL11send_reportEPKc
func F__ZN8feedbackL11send_reportEPKc(m *base.Module, l0 int32)

//go:linkname F_hp_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_hp_key_cmp
func F_hp_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_hp_rec_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_hp_rec_key_cmp
func F_hp_rec_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_hp_rb_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_hp_rb_make_key
func F_hp_rb_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_myrg_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_myrg_reset
func F_myrg_reset(m *base.Module, l0 int32) int32

//go:linkname F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String
func F__ZNK17Field_assoc_array10unpack_keyERK13Binary_stringP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item
func F__ZN24Type_handler_assoc_array25check_key_expression_typeEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZL22sp_get_assoc_array_keyP3THDP4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL22sp_get_assoc_array_keyP3THDP4ListI4ItemEb
func F__ZL22sp_get_assoc_array_keyP3THDP4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL32sp_get_assoc_array_next_or_priorP3THDP4ListI4ItemEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL32sp_get_assoc_array_next_or_priorP3THDP4ListI4ItemEb
func F__ZL32sp_get_assoc_array_next_or_priorP3THDP4ListI4ItemEb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String
func F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN26Item_field_packable_scalar4packEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN26Item_field_packable_scalar4packEv
func F__ZN26Item_field_packable_scalar4packEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5Inet612ascii_to_fbtEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Inet612ascii_to_fbtEPKcm
func F__ZN5Inet612ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Inet49to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK5Inet49to_stringEPcm
func F__ZNK5Inet49to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL5inet6v github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL5inet6v
func F__ZL5inet6v(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb0EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN6UUIDv79constructEPc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6UUIDv79constructEPc
func F__ZN6UUIDv79constructEPc(m *base.Module, l0 int32)

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8MDL_waitD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8MDL_waitD2Ev
func F__ZN8MDL_waitD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_lock18reschedule_waitersEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8MDL_lock18reschedule_waitersEv
func F__ZN8MDL_lock18reschedule_waitersEv(m *base.Module, l0 int32)

//go:linkname F__ZN11MDL_context16try_acquire_lockEP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context16try_acquire_lockEP11MDL_request
func F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd
func F__ZN11MDL_context13acquire_locksEP8I_P_ListI11MDL_request16I_P_List_adapterIS1_XadL_ZNS1_12next_in_listEEEXadL_ZNS1_12prev_in_listEEEE16I_P_List_counter21I_P_List_no_push_backIS1_EEd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket
func F__ZN11MDL_context27release_locks_stored_beforeE17enum_mdl_durationP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint
func F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed
func F__ZN11MDL_context19upgrade_shared_lockEP10MDL_ticket13enum_mdl_typed(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket
func F__ZN11MDL_context26release_all_locks_for_nameEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type
func F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11MDL_context27release_transactional_locksEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context27release_transactional_locksEP3THD
func F__ZN11MDL_context27release_transactional_locksEP3THD(m *base.Module, l0 int32)

//go:linkname F__Z11trans_beginP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11trans_beginP3THDj
func F__Z11trans_beginP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12trans_commitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12trans_commitP3THD
func F__Z12trans_commitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z21trans_commit_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21trans_commit_implicitP3THD
func F__Z21trans_commit_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z14trans_rollbackP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14trans_rollbackP3THD
func F__Z14trans_rollbackP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z23trans_rollback_implicitP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23trans_rollback_implicitP3THD
func F__Z23trans_rollback_implicitP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z17trans_commit_stmtP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trans_commit_stmtP3THD
func F__Z17trans_commit_stmtP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN10JOIN_CACHE4initEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10JOIN_CACHE4initEb
func F__ZN10JOIN_CACHE4initEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb
func F__ZN10JOIN_CACHE17read_record_fieldEP14st_cache_fieldb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10JOIN_CACHE11check_matchEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10JOIN_CACHE11check_matchEPh
func F__ZN10JOIN_CACHE11check_matchEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17JOIN_CACHE_HASHED4initEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17JOIN_CACHE_HASHED4initEb
func F__ZN17JOIN_CACHE_HASHED4initEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer
func F__ZN10DsMrr_impl10dsmrr_initEP7handlerP15st_range_seq_ifPvjjP17st_handler_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN10DsMrr_impl20close_second_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN10DsMrr_impl20close_second_handlerEv
func F__ZN10DsMrr_impl20close_second_handlerEv(m *base.Module, l0 int32)

//go:linkname F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate
func F__ZN10DsMrr_impl10dsmrr_infoEjjjjPjS0_P13Cost_estimate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64

//go:linkname F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD
func F__ZN12SJ_TMP_TABLE20sj_weedout_check_rowEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z26join_tab_execution_startupP13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26join_tab_execution_startupP13st_join_table
func F__Z26join_tab_execution_startupP13st_join_table(m *base.Module, l0 int32) int32

//go:linkname F__ZL41get_corresponding_item_for_in_subq_havingP3THDP4ItemP17Item_in_subselect github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZL41get_corresponding_item_for_in_subq_havingP3THDP4ItemP17Item_in_subselect
func F__ZL41get_corresponding_item_for_in_subq_havingP3THDP4ItemP17Item_in_subselect(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root
func F__ZL15set_many_valuesP3THDPvP19engine_option_valueP25st_ha_create_table_optionbP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root
func F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Apc_target20process_apc_requestsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Apc_target20process_apc_requestsEb
func F__ZN10Apc_target20process_apc_requestsEb(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZN21rpl_binlog_state_base4initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_base4initEv
func F__ZN21rpl_binlog_state_base4initEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21rpl_binlog_state_baseD2Ev
func F__ZN21rpl_binlog_state_baseD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid
func F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Gtid_index_writer5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Gtid_index_writer5closeEv
func F__ZN17Gtid_index_writer5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN13Explain_query12send_explainEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Explain_query12send_explainEP3THDb
func F__ZN13Explain_query12send_explainEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby
func F__ZN13Explain_query18print_explain_jsonEP18select_result_sinkby(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN13Explain_query13print_explainEP18select_result_sinkhb github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN13Explain_query13print_explainEP18select_result_sinkhb
func F__ZN13Explain_query13print_explainEP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL8push_strP3THDP4ListI4ItemEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8push_strP3THDP4ListI4ItemEPKc
func F__ZL8push_strP3THDP4ListI4ItemEPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb
func F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL11push_stringP3THDP4ListI4ItemEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL11push_stringP3THDP4ListI4ItemEP6String
func F__ZL11push_stringP3THDP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String
func F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK20Explain_table_access12fill_key_strEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK20Explain_table_access12fill_key_strEP6Stringb
func F__ZNK20Explain_table_access12fill_key_strEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20Explain_quick_select9print_keyEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20Explain_quick_select9print_keyEP6String
func F__ZN20Explain_quick_select9print_keyEP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb
func F__ZNK20Explain_table_access16fill_key_len_strEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL10write_itemP11Json_writerP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL10write_itemP11Json_writerP4Item
func F__ZL10write_itemP11Json_writerP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb
func F__ZN21Explain_aggr_filesort18print_json_membersEP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20Explain_quick_select10print_jsonEP11Json_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Explain_quick_select10print_jsonEP11Json_writer
func F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18trace_engine_statsP7handlerP11Json_writer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18trace_engine_statsP7handlerP11Json_writer
func F__ZL18trace_engine_statsP7handlerP11Json_writer(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20delete_explain_queryP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20delete_explain_queryP3LEX
func F__Z20delete_explain_queryP3LEX(m *base.Module, l0 int32)

//go:linkname F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery
func F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string
func F__ZN6Schema12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset
func F__ZN48Lex_extended_charset_extended_collation_attrs_st19merge_exact_charsetEP8Sql_usedRK24Charset_collation_map_stRK17Lex_exact_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK12Type_handler26is_traditional_scalar_typeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK12Type_handler26is_traditional_scalar_typeEv
func F__ZNK12Type_handler26is_traditional_scalar_typeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st
func F__ZNK12Type_handler27create_item_method_or_errorEP3THDNS_20object_method_type_tERK13Lex_ident_sysS5_P4ListI4ItemERK16Lex_ident_cli_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4VDec3setEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4VDec3setEP4Item
func F__ZN4VDec3setEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t
func F__ZN15Temporal_hybridC2EP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej
func F__ZNK26Timestamp_or_zero_datetime9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj
func F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item
func F__ZN19Interval_DDhhmmssff3fspEP3THDP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE
func F__ZN4Time14make_from_itemEP3THDPiP4ItemNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim
func F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t
func F__ZN18Temporal_with_date14make_from_itemEP3THDP4Item11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8DatetimeC2EP3THDRK10my_timeval github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8DatetimeC2EP3THDRK10my_timeval
func F__ZN8DatetimeC2EP3THDRK10my_timeval(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t
func F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_
func F__ZNK12Type_handler25print_item_value_temporalEP3THDP4ItemP6StringRK4NameS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD
func F__ZNK26Timestamp_or_zero_datetime11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK10StringPack4packEPhPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10StringPack4packEPhPKh
func F__ZNK10StringPack4packEPhPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z40Type_collection_geometry_handler_by_nameRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z40Type_collection_geometry_handler_by_nameRK25st_mysql_const_lex_string
func F__Z40Type_collection_geometry_handler_by_nameRK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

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

//go:linkname F__ZN11TDC_element5flushEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11TDC_element5flushEP3THDb
func F__ZN11TDC_element5flushEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN21Partition_read_cursor4nextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN21Partition_read_cursor4nextEv
func F__ZN21Partition_read_cursor4nextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Table_read_cursor5fetchEv github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN17Table_read_cursor5fetchEv
func F__ZN17Table_read_cursor5fetchEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11With_clause18check_dependenciesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11With_clause18check_dependenciesEv
func F__ZN11With_clause18check_dependenciesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit
func F__ZN3LEX25resolve_references_to_cteEP10TABLE_LISTPS1_P18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid
func F__ZN19sequence_definition14truncate_valueERK15Longlong_hybrid(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ZN8SEQUENCE18read_stored_valuesEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8SEQUENCE18read_stored_valuesEP5TABLE
func F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD25create_and_open_tmp_tableEP34st_mysql_const_unsigned_lex_stringPKcRK12Lex_ident_dbRK15Lex_ident_tableb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD25create_and_open_tmp_tableEP34st_mysql_const_unsigned_lex_stringPKcRK12Lex_ident_dbRK15Lex_ident_tableb
func F__ZN3THD25create_and_open_tmp_tableEP34st_mysql_const_unsigned_lex_stringPKcRK12Lex_ident_dbRK15Lex_ident_tableb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table
func F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20drop_temporary_tableEP5TABLEPbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD20drop_temporary_tableEP5TABLEPbb
func F__ZN3THD20drop_temporary_tableEP5TABLEPbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE
func F__ZN3THD20find_temporary_tableEPK10TABLE_LISTNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD21open_temporary_tablesEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD21open_temporary_tablesEP10TABLE_LIST
func F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_
func F__ZN3THD22rename_temporary_tableEP5TABLEPK25st_mysql_const_lex_stringS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST
func F__ZN3THD38close_unused_temporary_table_instancesEPK10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26backup_set_alter_copy_lockP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26backup_set_alter_copy_lockP3THDP5TABLE
func F__Z26backup_set_alter_copy_lockP3THDP5TABLE(m *base.Module, l0 int32)

//go:linkname F__Z28backup_reset_alter_copy_lockP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28backup_reset_alter_copy_lockP3THD
func F__Z28backup_reset_alter_copy_lockP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z13backup_unlockP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13backup_unlockP3THD
func F__Z13backup_unlockP3THD(m *base.Module, l0 int32)

//go:linkname F__Z14backup_log_ddlPK15backup_log_info github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z14backup_log_ddlPK15backup_log_info
func F__Z14backup_log_ddlPK15backup_log_info(m *base.Module, l0 int32)

//go:linkname F__ZN18table_value_constr4execEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZN18table_value_constr4execEP13st_select_lex
func F__ZN18table_value_constr4execEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15print_list_itemP6StringP4ListI4ItemE15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15print_list_itemP6StringP4ListI4ItemE15enum_query_type
func F__Z15print_list_itemP6StringP4ListI4ItemE15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN17Opt_trace_contextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17Opt_trace_contextD2Ev
func F__ZN17Opt_trace_contextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st
func F__ZN15Opt_trace_start14init_traceableEP3THDP10TABLE_LIST16enum_sql_commandP4ListI12set_var_baseEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN15Opt_trace_startD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Opt_trace_startD2Ev
func F__ZN15Opt_trace_startD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer14add_table_nameEPK5TABLE
func F__ZN11Json_writer14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer7add_strEP4Item
func F__ZN11Json_writer7add_strEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9XID_STATE24check_has_uncommitted_xaEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9XID_STATE24check_has_uncommitted_xaEv
func F__ZNK9XID_STATE24check_has_uncommitted_xaEv(m *base.Module, l0 int32) int32

//go:linkname F__Z23xa_trans_force_rollbackP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23xa_trans_force_rollbackP3THD
func F__Z23xa_trans_force_rollbackP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZL20xa_trans_rolled_backP17XID_cache_element github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL20xa_trans_rolled_backP17XID_cache_element
func F__ZL20xa_trans_rolled_backP17XID_cache_element(m *base.Module, l0 int32) int32

//go:linkname F__ZL24trans_xa_get_backup_lockP3THDP11MDL_request github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL24trans_xa_get_backup_lockP3THDP11MDL_request
func F__ZL24trans_xa_get_backup_lockP3THDP11MDL_request(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E
func F__Z21xa_recover_get_fieldsP3THDP4ListI4ItemEPPFcPvS5_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN22Json_table_nested_path5printEP3THDPPP5FieldP6StringR18List_iterator_fastI17Json_table_columnEPPS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN22Json_table_nested_path5printEP3THDPPP5FieldP6StringR18List_iterator_fastI17Json_table_columnEPPS9_
func F__ZN22Json_table_nested_path5printEP3THDPPP5FieldP6StringR18List_iterator_fastI17Json_table_columnEPPS9_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm
func F__ZNK8sp_instr27print_cmd_and_array_elementEP6StringRK25st_mysql_const_lex_stringS4_S4_jm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZNK9sp_cursor14check_for_openEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK9sp_cursor14check_for_openEP3THDb
func F__ZNK9sp_cursor14check_for_openEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st
func F__ZN24Optimizer_hint_tokenizer9get_tokenEPK15charset_info_st(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys
func F__ZNK21Optimizer_hint_parser13Semijoin_hint19resolve_for_qb_nameEP13Parse_contextbPK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys github.com/masahitojp/mariamem/internal/generatedgo/code/p5.F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys
func F__ZNK21Optimizer_hint_parser13Subquery_hint19resolve_for_qb_nameEP13Parse_contextN24Optimizer_hint_tokenizer7TokenIDEPK13Lex_ident_sys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule
func F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z12get_qb_hintsP13Parse_context github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12get_qb_hintsP13Parse_context
func F__Z12get_qb_hintsP13Parse_context(m *base.Module, l0 int32) int32

//go:linkname F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb
func F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string
func F__ZNK9Opt_hints12find_by_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb
func F__Z15get_table_hintsP13Parse_contextRK13Lex_ident_sysP12Opt_hints_qb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z32store_table_definitions_in_traceP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z32store_table_definitions_in_traceP3THD
func F__Z32store_table_definitions_in_traceP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZNK8Sql_path11lex_cstringEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK8Sql_path11lex_cstringEP11st_mem_root
func F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm
func F__ZZN16Master_info_file22Heartbeat_period_value12from_decimalERjRK12st_decimal_tRbEN16Decimal_from_strC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)
