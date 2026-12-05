package p5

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

//go:linkname F___wasi_poll_oneoff github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wasi_poll_oneoff
func F___wasi_poll_oneoff(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F___clock_gettime github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___clock_gettime
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_getcwd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wasi_getcwd
func F___wasi_getcwd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___wasi_sock_addr_local github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wasi_sock_addr_local
func F___wasi_sock_addr_local(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F___fwritex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F___fwritex
func F___fwritex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fwrite
func F_fwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wcrtomb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wcrtomb
func F_wcrtomb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___ashlti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___ashlti3
func F___ashlti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___lshrti3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___lshrti3
func F___lshrti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F___multf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___multf3
func F___multf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F___addtf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___addtf3
func F___addtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F_printf_core github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_printf_core
func F_printf_core(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vsnprintf
func F_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_abort github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_abort
func F_abort(m *base.Module)

//go:linkname F_dlmalloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_dlmalloc
func F_dlmalloc(m *base.Module, l0 int32) int32

//go:linkname F_dlfree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_dlfree
func F_dlfree(m *base.Module, l0 int32)

//go:linkname F_internal_memalign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_internal_memalign
func F_internal_memalign(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_malloc_usable_size github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_malloc_usable_size
func F_malloc_usable_size(m *base.Module, l0 int32) int32

//go:linkname F_strdup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_strdup
func F_strdup(m *base.Module, l0 int32) int32

//go:linkname F___stpcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___stpcpy
func F___stpcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strcpy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strcpy
func F_strcpy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strncmp github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strncmp
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_strcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_strcmp
func F_strcmp(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F___muloti4 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___muloti4
func F___muloti4(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F_openat github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_openat
func F_openat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_memcmp github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_memcmp
func F_memcmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_access github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_access
func F_access(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_unlink github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_unlink
func F_unlink(m *base.Module, l0 int32) int32

//go:linkname F___strchrnul github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___strchrnul
func F___strchrnul(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getenv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_getenv
func F_getenv(m *base.Module, l0 int32) int32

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

//go:linkname F___wrap_pwrite github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___wrap_pwrite
func F___wrap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F___wrap_close github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___wrap_close
func F___wrap_close(m *base.Module, l0 int32) int32

//go:linkname F___wrap_malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___wrap_malloc
func F___wrap_malloc(m *base.Module, l0 int32) int32

//go:linkname F___wrap_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___wrap_calloc
func F___wrap_calloc(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_exit github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_exit
func F_exit(m *base.Module, l0 int32)

//go:linkname F___abort_message github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___abort_message
func F___abort_message(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm
func F__ZN10__cxxabiv130__aligned_malloc_with_fallbackEm(m *base.Module, l0 int32) int32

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

//go:linkname F___cxa_rethrow github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___cxa_rethrow
func F___cxa_rethrow(m *base.Module)

//go:linkname F___cxa_rethrow_primary_exception github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F___cxa_rethrow_primary_exception
func F___cxa_rethrow_primary_exception(m *base.Module, l0 int32)

//go:linkname F__ZSt9terminatev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZSt9terminatev
func F__ZSt9terminatev(m *base.Module)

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

//go:linkname F___toread github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F___toread
func F___toread(m *base.Module, l0 int32) int32

//go:linkname F___shgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___shgetc
func F___shgetc(m *base.Module, l0 int32) int32

//go:linkname F___intscan github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___intscan
func F___intscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname F_strtoull github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_strtoull
func F_strtoull(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoll github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_strtoll
func F_strtoll(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F_strtoul github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_strtoul
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___divtf3 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F___divtf3
func F___divtf3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64)

//go:linkname F___floatscan github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___floatscan
func F___floatscan(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt11logic_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt11logic_errorC2EPKc
func F__ZNSt11logic_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZNSt13runtime_errorC2ERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt13runtime_errorC2EPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt13runtime_errorC2EPKc
func F__ZNSt13runtime_errorC2EPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__221__throw_runtime_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__221__throw_runtime_errorEPKc
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE21__grow_by_and_replaceEmmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE20__throw_out_of_rangeB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmmc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmmc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmmc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE25__init_copy_ctor_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_externalEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE6insertEmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE17__assign_no_aliasILb0EEERS5_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE9push_backEc(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__ZNSt3__29to_stringEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__29to_stringEy
func F__ZNSt3__29to_stringEy(m *base.Module, l0 int32, l1 int64)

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

//go:linkname F_sysconf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sysconf
func F_sysconf(m *base.Module, l0 int32) int32

//go:linkname F_clock_nanosleep github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_clock_nanosleep
func F_clock_nanosleep(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt13exception_ptrD2Ev
func F__ZNSt13exception_ptrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt13exception_ptraSERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt13exception_ptraSERKS_
func F__ZNSt13exception_ptraSERKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219__shared_weak_count14__release_weakEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219__shared_weak_count14__release_weakEv
func F__ZNSt3__219__shared_weak_count14__release_weakEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE
func F__ZNSt3__220__throw_future_errorB8ne200100ENS_11future_errcE(m *base.Module, l0 int32)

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

//go:linkname F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE
func F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE
func F__ZNSt3__218condition_variable15__do_timed_waitERNS_11unique_lockINS_5mutexEEENS_6chrono10time_pointINS5_12system_clockENS5_8durationIxNS_5ratioILx1ELx1000000000EEEEEEE(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZNSt3__25mutex4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__25mutex4lockEv
func F__ZNSt3__25mutex4lockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__25mutex6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__25mutex6unlockEv
func F__ZNSt3__25mutex6unlockEv(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26chrono12system_clock3nowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26chrono12system_clock3nowEv
func F__ZNSt3__26chrono12system_clock3nowEv(m *base.Module) int64

//go:linkname F__ZNSt3__26chrono12steady_clock3nowEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26chrono12steady_clock3nowEv
func F__ZNSt3__26chrono12steady_clock3nowEv(m *base.Module) int64

//go:linkname F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev
func F__ZNSt3__210shared_ptrI7SessionED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager13statsUnlockedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7Manager13statsUnlockedEv
func F__ZN7Manager13statsUnlockedEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEC2B8ne200100ILi0EEEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager5frameEijRKNSt3__210shared_ptrI7SessionEEyNS0_12basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32)

//go:linkname F__ZN7Manager10tryCaptureERK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7Manager10tryCaptureERK5Frame
func F__ZN7Manager10tryCaptureERK5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager5matchERK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager5matchERK5Frame
func F__ZN7Manager5matchERK5Frame(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE
func F__ZN7Manager12poisonLockedERKNSt3__212basic_stringIcNS0_11char_traitsIcEENS0_9allocatorIcEEEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager7quiesceERK5Frame github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7Manager7quiesceERK5Frame
func F__ZN7Manager7quiesceERK5Frame(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev
func F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZSt28__throw_bad_array_new_lengthB8ne200100v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZSt28__throw_bad_array_new_lengthB8ne200100v
func F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m *base.Module)

//go:linkname F__ZN7Session7closeIOEi github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7Session7closeIOEi
func F__ZN7Session7closeIOEi(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager12scheduleKillERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE
func F__ZN7Manager5stateERKNSt3__210shared_ptrI7SessionEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPNS_10shared_ptrI7SessionEENS_9allocatorIS4_EEE12emplace_backIJS4_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26threadC2IZN7Manager4openERK5FrameEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS8_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26threadC2IZN7Manager4openERK5FrameEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS8_DpOT0_
func F__ZNSt3__26threadC2IZN7Manager4openERK5FrameEUlvE_JETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS8_DpOT0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZZN7Manager4openERK5FrameENUlvE_D2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZZN7Manager4openERK5FrameENUlvE_D2Ev
func F__ZZN7Manager4openERK5FrameENUlvE_D2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN7Manager22retirePeerOutputLockedEP7Session github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7Manager22retirePeerOutputLockedEP7Session
func F__ZN7Manager22retirePeerOutputLockedEP7Session(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7Manager5admitEP7Session github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7Manager5admitEP7Session
func F__ZN7Manager5admitEP7Session(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm
func F__ZNSt3__25dequeIhNS_9allocatorIhEEE20__add_front_capacityEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm
func F__ZNSt3__25dequeIhNS_9allocatorIhEEE19__add_back_capacityEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_message_stderr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_message_stderr
func F_my_message_stderr(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_gcvt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_gcvt
func F_my_gcvt(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_strtod github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strtod
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64

//go:linkname F_my_atof github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_atof
func F_my_atof(m *base.Module, l0 int32) float64

//go:linkname F_tolower github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tolower
func F_tolower(m *base.Module, l0 int32) int32

//go:linkname F_strmake github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strmake
func F_strmake(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_context_weight_find github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_context_weight_find
func F_my_uca_context_weight_find(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_ucs2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_strnncollsp_onelevel_ucs2
func F_my_uca_strnncollsp_onelevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_level_booster_simple_prefix_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_uca_level_booster_simple_prefix_cmp
func F_my_uca_level_booster_simple_prefix_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_uca_scanner_next_utf8mb3 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_uca_scanner_next_utf8mb3
func F_my_uca_scanner_next_utf8mb3(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnncollsp_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnncollsp_onelevel_utf8mb4
func F_my_uca_strnncollsp_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_my_uca_strnncollsp_nchars_onelevel_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_strnncollsp_nchars_onelevel_utf8mb4
func F_my_uca_strnncollsp_nchars_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_uca_scanner_next_no_contractions_utf8mb4 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_uca_scanner_next_no_contractions_utf8mb4
func F_my_uca_scanner_next_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_scanner_next_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_uca_scanner_next_utf32
func F_my_uca_scanner_next_utf32(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_nopad_onelevel_utf32 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_strnxfrm_nopad_onelevel_utf32
func F_my_uca_strnxfrm_nopad_onelevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_uca_scanner_next_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_uca_scanner_next_utf16
func F_my_uca_scanner_next_utf16(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_uca_strnxfrm_onelevel_utf16 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_uca_strnxfrm_onelevel_utf16
func F_my_uca_strnxfrm_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname F_my_char_weight_put github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_char_weight_put
func F_my_char_weight_put(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_uca_level_booster_populate github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_uca_level_booster_populate
func F_my_uca_level_booster_populate(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_mb_wc_utf8mb4_quick github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_mb_wc_utf8mb4_quick
func F_my_mb_wc_utf8mb4_quick(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_sort_utf8mb3_nopad github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_hash_sort_utf8mb3_nopad
func F_my_hash_sort_utf8mb3_nopad(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_error github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_error
func F_my_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_my_message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_message
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_convert_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_convert_dirname
func F_convert_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_sync github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_sync
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_my_open_parent_dir_nosymlinks github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_open_parent_dir_nosymlinks
func F_my_open_parent_dir_nosymlinks(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_socket github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_socket
func F_socket(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fread github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fread
func F_fread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_unpack_dirname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_unpack_dirname
func F_unpack_dirname(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hrtime github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hrtime
func F_my_hrtime(m *base.Module) int64

//go:linkname F_my_once_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_once_alloc
func F_my_once_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_large_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_large_free
func F_my_large_free(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F_safe_lexcstrdup_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_safe_lexcstrdup_root
func F_safe_lexcstrdup_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_lex_string_casedn_root github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_lex_string_casedn_root
func F_lex_string_casedn_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_init_dynamic_array2 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_init_dynamic_array2
func F_init_dynamic_array2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_alloc_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_alloc_dynamic
func F_alloc_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_pop_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_pop_dynamic
func F_pop_dynamic(m *base.Module, l0 int32) int32

//go:linkname F_set_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_set_dynamic
func F_set_dynamic(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_allocate_dynamic github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_allocate_dynamic
func F_allocate_dynamic(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_my_hash_reset github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_hash_reset
func F_my_hash_reset(m *base.Module, l0 int32)

//go:linkname F_my_hash_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_hash_search
func F_my_hash_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_hash_first_from_hash_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_first_from_hash_value
func F_my_hash_first_from_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_hash_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_hash_delete
func F_my_hash_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_hash_element github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_hash_element
func F_my_hash_element(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_strxmov github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_strxmov
func F_strxmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F___pthread_once github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___pthread_once
func F___pthread_once(m *base.Module)

//go:linkname F_my_strnncoll_tis620 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_strnncoll_tis620
func F_my_strnncoll_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F___lctrans_impl github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F___lctrans_impl
func F___lctrans_impl(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_qsort github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort
func F_my_qsort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_my_dirend github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_dirend
func F_my_dirend(m *base.Module, l0 int32)

//go:linkname F_my_dir github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_dir
func F_my_dir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_stat github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_my_stat
func F_my_stat(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_register_filename github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_register_filename
func F_my_register_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_close github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_close
func F_my_close(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_read github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_read
func F_my_read(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_get_charset_name github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_get_charset_name
func F_get_charset_name(m *base.Module, l0 int32) int32

//go:linkname F_get_charset_by_csname github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_get_charset_by_csname
func F_get_charset_by_csname(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_resolve_charset github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_resolve_charset
func F_resolve_charset(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_resolve_collation github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_resolve_collation
func F_resolve_collation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_end github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_end
func F_my_end(m *base.Module, l0 int32)

//go:linkname F__my_thread_var github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__my_thread_var
func F__my_thread_var(m *base.Module) int32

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

//go:linkname F_my_convert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_convert
func F_my_convert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_my_convert_fix github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_convert_fix
func F_my_convert_fix(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_longlong10_to_str github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong10_to_str
func F_longlong10_to_str(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname F_my_vsnprintf_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_vsnprintf_ex
func F_my_vsnprintf_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_vsnprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_my_vsnprintf
func F_my_vsnprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_snprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_snprintf
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_vsscanf github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_vsscanf
func F_vsscanf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_random_bytes github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_random_bytes
func F_my_random_bytes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_FreeCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeCRL
func F_FreeCRL(m *base.Module, l0 int32, l1 int32)

//go:linkname F_CheckCertCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_CheckCertCRL
func F_CheckCertCRL(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BufferLoadCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BufferLoadCRL
func F_BufferLoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_BufferStoreCRL github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_BufferStoreCRL
func F_BufferStoreCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DupCRL_list github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DupCRL_list
func F_DupCRL_list(m *base.Module, l0 int32) int32

//go:linkname F_SSL_CtxResourceFree github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SSL_CtxResourceFree
func F_SSL_CtxResourceFree(m *base.Module, l0 int32)

//go:linkname F_FreeX509Name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeX509Name
func F_FreeX509Name(m *base.Module, l0 int32)

//go:linkname F_FreeX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeX509
func F_FreeX509(m *base.Module, l0 int32)

//go:linkname F_VerifyRsaSign github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_VerifyRsaSign
func F_VerifyRsaSign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_EccSharedSecret github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_EccSharedSecret
func F_EccSharedSecret(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_EccMakeKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_EccMakeKey
func F_EccMakeKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_DhGenKeyPair github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DhGenKeyPair
func F_DhGenKeyPair(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_DhAgree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_DhAgree
func F_DhAgree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_SendAlert_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SendAlert_ex
func F_SendAlert_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SendAlert github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_SendAlert
func F_SendAlert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Free_HS_Hashes github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_Free_HS_Hashes
func F_Free_HS_Hashes(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_ResourceFree github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_ResourceFree
func F_wolfSSL_ResourceFree(m *base.Module, l0 int32)

//go:linkname F_LowResTimer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_LowResTimer
func F_LowResTimer(m *base.Module) int32

//go:linkname F_SendBuffered github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SendBuffered
func F_SendBuffered(m *base.Module, l0 int32) int32

//go:linkname F_MatchDomainName github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_MatchDomainName
func F_MatchDomainName(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_CopyDecodedToX509 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_CopyDecodedToX509
func F_CopyDecodedToX509(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_DoVerifyCallback github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_DoVerifyCallback
func F_DoVerifyCallback(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DecodePrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_DecodePrivateKey
func F_DecodePrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BuildCertHashes github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildCertHashes
func F_BuildCertHashes(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_BuildMessage github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_BuildMessage
func F_BuildMessage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_ReceiveData github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ReceiveData
func F_ReceiveData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetErrorString github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetErrorString
func F_SetErrorString(m *base.Module, l0 int32, l1 int32)

//go:linkname F_SendHandshakeMsg github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SendHandshakeMsg
func F_SendHandshakeMsg(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_SetKeysSide github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SetKeysSide
func F_SetKeysSide(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_FreeAll github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TLSX_KeyShare_FreeAll
func F_TLSX_KeyShare_FreeAll(m *base.Module, l0 int32)

//go:linkname F_TLSX_PopulateSupportedGroups github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_TLSX_PopulateSupportedGroups
func F_TLSX_PopulateSupportedGroups(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_TLSX_KeyShare_Use github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_TLSX_KeyShare_Use
func F_TLSX_KeyShare_Use(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_ftell github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ftell
func F_ftell(m *base.Module, l0 int32) int32

//go:linkname F___fseeko github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F___fseeko
func F___fseeko(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F_fseek github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_fseek
func F_fseek(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_fgets github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_fgets
func F_fgets(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_EVP_CIPHER_CTX_new
func F_wolfSSL_EVP_CIPHER_CTX_new(m *base.Module) int32

//go:linkname F_wolfSSL_EVP_CIPHER_CTX_free github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_EVP_CIPHER_CTX_free
func F_wolfSSL_EVP_CIPHER_CTX_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_EVP_CipherFinal github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_EVP_CipherFinal
func F_wolfSSL_EVP_CipherFinal(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EVP_CipherUpdate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_EVP_CipherUpdate
func F_wolfSSL_EVP_CipherUpdate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wolfSSL_RSA_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_RSA_free
func F_wolfSSL_RSA_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_DH_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_DH_free
func F_wolfSSL_DH_free(m *base.Module, l0 int32)

//go:linkname F__DH_compute_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__DH_compute_key
func F__DH_compute_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetECKeyExternal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_SetECKeyExternal
func F_SetECKeyExternal(m *base.Module, l0 int32) int32

//go:linkname F_EvpMd2MacType github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_EvpMd2MacType
func F_EvpMd2MacType(m *base.Module, l0 int32) int32

//go:linkname F_ec_point_external_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ec_point_external_set
func F_ec_point_external_set(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_ECDSA_sign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ECDSA_sign
func F_wolfSSL_ECDSA_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_d2i_ECDSA_SIG github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_d2i_ECDSA_SIG
func F_wolfSSL_d2i_ECDSA_SIG(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_KEY_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_EC_KEY_new_ex
func F_wolfSSL_EC_KEY_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_DH_new github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_DH_new
func F_wolfSSL_DH_new(m *base.Module) int32

//go:linkname F_SetDhExternal_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_SetDhExternal_ex
func F_SetDhExternal_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_RSA_new_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_RSA_new_ex
func F_wolfSSL_RSA_new_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_EVP_DigestFinal_Common github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_EVP_DigestFinal_Common
func F_wolfSSL_EVP_DigestFinal_Common(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_EVP_get_digestbyname github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_EVP_get_digestbyname
func F_wolfSSL_EVP_get_digestbyname(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_EVP_get_hashinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EVP_get_hashinfo
func F_wolfSSL_EVP_get_hashinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_EC_POINT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_EC_POINT_free
func F_wolfSSL_EC_POINT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_MD5_Init github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_MD5_Init
func F_wolfSSL_MD5_Init(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_MD5_Update github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_MD5_Update
func F_wolfSSL_MD5_Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_BIO_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_BIO_write
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_MD5_Final github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_MD5_Final
func F_wolfSSL_MD5_Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CertManagerNew_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CertManagerNew_ex
func F_wolfSSL_CertManagerNew_ex(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CertManagerLoadCABufferType github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_CertManagerLoadCABufferType
func F_wolfSSL_CertManagerLoadCABufferType(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_ProcessBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ProcessBuffer
func F_ProcessBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wolfSSL_CTX_load_verify_locations_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_CTX_load_verify_locations_ex
func F_wolfSSL_CTX_load_verify_locations_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfssl_read_file_static github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfssl_read_file_static
func F_wolfssl_read_file_static(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ProcessFile github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_ProcessFile
func F_ProcessFile(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wolfSSL_FreeSession github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_FreeSession
func F_wolfSSL_FreeSession(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_GetSessionFromCache github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_GetSessionFromCache
func F_wolfSSL_GetSessionFromCache(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_wolfSSL_X509_d2i_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_d2i_ex
func F_wolfSSL_X509_d2i_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ASN1_OBJECT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_OBJECT_free
func F_wolfSSL_ASN1_OBJECT_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_d2i_ASN1_OBJECT github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_d2i_ASN1_OBJECT
func F_wolfSSL_d2i_ASN1_OBJECT(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_ASN1_STRING_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_free
func F_wolfSSL_ASN1_STRING_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_ASN1_STRING_set github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_ASN1_STRING_set
func F_wolfSSL_ASN1_STRING_set(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_RSA_LoadDer_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_RSA_LoadDer_ex
func F_wolfSSL_RSA_LoadDer_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pem_read_bio_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_pem_read_bio_key
func F_pem_read_bio_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfssl_read_file github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfssl_read_file
func F_wolfssl_read_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfssl_dhparams_read_pem github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_dhparams_read_pem
func F_wolfssl_dhparams_read_pem(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_ECPoint_d2i github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_ECPoint_d2i
func F_wolfSSL_ECPoint_d2i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_d2i_make_pkey github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_d2i_make_pkey
func F_d2i_make_pkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_pem_write_data github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_pem_write_data
func F_pem_write_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wolfSSL_accept github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_accept
func F_wolfSSL_accept(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_connect
func F_wolfSSL_connect(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_CTX_use_certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_CTX_use_certificate
func F_wolfSSL_CTX_use_certificate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_CTX_use_PrivateKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_CTX_use_PrivateKey
func F_wolfSSL_CTX_use_PrivateKey(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_get_peer_certificate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_get_peer_certificate
func F_wolfSSL_get_peer_certificate(m *base.Module, l0 int32) int32

//go:linkname F_set_curves_list github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_set_curves_list
func F_set_curves_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_OBJ_nid2obj_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_OBJ_nid2obj_ex
func F_wolfSSL_OBJ_nid2obj_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_X509_EXTENSION_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_X509_EXTENSION_free
func F_wolfSSL_X509_EXTENSION_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_GENERAL_NAME_type_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_GENERAL_NAME_type_free
func F_wolfSSL_GENERAL_NAME_type_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_dns_entry_othername_to_gn github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_dns_entry_othername_to_gn
func F_wolfssl_dns_entry_othername_to_gn(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_BASIC_CONSTRAINTS_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_BASIC_CONSTRAINTS_free
func F_wolfSSL_BASIC_CONSTRAINTS_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_AUTHORITY_KEYID_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_AUTHORITY_KEYID_free
func F_wolfSSL_AUTHORITY_KEYID_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_GENERAL_NAME_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wolfSSL_GENERAL_NAME_new
func F_wolfSSL_GENERAL_NAME_new(m *base.Module) int32

//go:linkname F_wolfSSL_GENERAL_NAME_set_type github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfSSL_GENERAL_NAME_set_type
func F_wolfSSL_GENERAL_NAME_set_type(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_d2i_X509_NAME github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wolfSSL_d2i_X509_NAME
func F_wolfSSL_d2i_X509_NAME(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_DIST_POINT_new github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_DIST_POINT_new
func F_wolfSSL_DIST_POINT_new(m *base.Module) int32

//go:linkname F_wolfSSL_DIST_POINT_free github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_DIST_POINT_free
func F_wolfSSL_DIST_POINT_free(m *base.Module, l0 int32)

//go:linkname F_ConvertBaseEntryToSubtreeStack github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ConvertBaseEntryToSubtreeStack
func F_ConvertBaseEntryToSubtreeStack(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wolfSSL_i2d_X509_NAME_canon github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_i2d_X509_NAME_canon
func F_wolfSSL_i2d_X509_NAME_canon(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_loadX509orX509REQFromBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_loadX509orX509REQFromBuffer
func F_loadX509orX509REQFromBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_X509PrintSerial_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_X509PrintSerial_ex
func F_X509PrintSerial_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_X509StoreLoadCertBuffer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_X509StoreLoadCertBuffer
func F_X509StoreLoadCertBuffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_X509CRLPrintSignature github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_X509CRLPrintSignature
func F_X509CRLPrintSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wolfSSL_X509_ALGOR_free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_X509_ALGOR_free
func F_wolfSSL_X509_ALGOR_free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_X509_sign github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_X509_sign
func F_wolfSSL_X509_sign(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wolfSSL_X509_NAME_ENTRY_free github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wolfSSL_X509_NAME_ENTRY_free
func F_wolfSSL_X509_NAME_ENTRY_free(m *base.Module, l0 int32)

//go:linkname F_wolfssl_x509_name_entry_set github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wolfssl_x509_name_entry_set
func F_wolfssl_x509_name_entry_set(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_BuildTls13Message github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_BuildTls13Message
func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wolfSSL_connect_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_connect_TLSv13
func F_wolfSSL_connect_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_accept_TLSv13 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wolfSSL_accept_TLSv13
func F_wolfSSL_accept_TLSv13(m *base.Module, l0 int32) int32

//go:linkname F_wc_AesSetKeyLocal github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_AesSetKeyLocal
func F_wc_AesSetKeyLocal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AesDecrypt_C github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_AesDecrypt_C
func F_AesDecrypt_C(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_wc_AesCbcEncrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_AesCbcEncrypt
func F_wc_AesCbcEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_AesCbcDecrypt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_AesCbcDecrypt
func F_wc_AesCbcDecrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SizeASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_SizeASN_Items
func F_SizeASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_SetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_SetASN_Items
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_GetASN_Items github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetASN_Items
func F_GetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_OidFromId github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_OidFromId
func F_OidFromId(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_GetASNHeader_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_GetASNHeader_ex
func F_GetASNHeader_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_DecodeRsaPssParams github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_DecodeRsaPssParams
func F_DecodeRsaPssParams(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ToTraditionalInline_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalInline_ex2
func F_ToTraditionalInline_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_RsaPublicKeyDecode_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_RsaPublicKeyDecode_ex
func F_wc_RsaPublicKeyDecode_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_CheckPrivateKeyCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CheckPrivateKeyCert
func F_wc_CheckPrivateKeyCert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_TraditionalEnc_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_TraditionalEnc_ex
func F_TraditionalEnc_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_DecryptPKCS8Key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_DecryptPKCS8Key
func F_wc_DecryptPKCS8Key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_DecryptContent github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_DecryptContent
func F_DecryptContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ToTraditionalEnc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ToTraditionalEnc
func F_ToTraditionalEnc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_AltNameNew github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_AltNameNew
func F_AltNameNew(m *base.Module, l0 int32) int32

//go:linkname F_FreeDecodedCert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_FreeDecodedCert
func F_FreeDecodedCert(m *base.Module, l0 int32)

//go:linkname F_FreeSignatureCtx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_FreeSignatureCtx
func F_FreeSignatureCtx(m *base.Module, l0 int32)

//go:linkname F_SetEccPublicKey github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_SetEccPublicKey
func F_SetEccPublicKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_ExtractDate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ExtractDate
func F_ExtractDate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_GetFormattedTime github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_GetFormattedTime
func F_GetFormattedTime(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ValidateDateWithTime github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_ValidateDateWithTime
func F_wc_ValidateDateWithTime(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F_wc_Time github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Time
func F_wc_Time(m *base.Module, l0 int32) int64

//go:linkname F_wc_EccPublicKeyDecode github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_EccPublicKeyDecode
func F_wc_EccPublicKeyDecode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_ParseCertRelative github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ParseCertRelative
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_CertGetPubKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_CertGetPubKey
func F_wc_CertGetPubKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_FreeSigner github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeSigner
func F_FreeSigner(m *base.Module, l0 int32, l1 int32)

//go:linkname F_FreeSignerTable github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_FreeSignerTable
func F_FreeSignerTable(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_FreeDer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_FreeDer
func F_FreeDer(m *base.Module, l0 int32)

//go:linkname F_wc_EncryptedInfoGet github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_EncryptedInfoGet
func F_wc_EncryptedInfoGet(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_DerToPemEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_DerToPemEx
func F_wc_DerToPemEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_PemToDer github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_PemToDer
func F_PemToDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_ParseKeyUsageStr github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ParseKeyUsageStr
func F_ParseKeyUsageStr(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_BuildEccKeyDer github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_BuildEccKeyDer
func F_wc_BuildEccKeyDer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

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

//go:linkname F_pow github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_pow
func F_pow(m *base.Module, l0 float64, l1 float64) float64

//go:linkname F_wc_InitDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitDhKey
func F_wc_InitDhKey(m *base.Module, l0 int32) int32

//go:linkname F_wc_FreeDhKey github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_FreeDhKey
func F_wc_FreeDhKey(m *base.Module, l0 int32) int32

//go:linkname F__DhSetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__DhSetKey
func F__DhSetKey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ecc_new_point github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_new_point
func F_wc_ecc_new_point(m *base.Module) int32

//go:linkname F_wc_ecc_copy_point github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_copy_point
func F_wc_ecc_copy_point(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_ecc_is_valid_idx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ecc_is_valid_idx
func F_wc_ecc_is_valid_idx(m *base.Module, l0 int32) int32

//go:linkname F_wc_ecc_curve_load github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ecc_curve_load
func F_wc_ecc_curve_load(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ecc_point_is_at_infinity github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_point_is_at_infinity
func F_wc_ecc_point_is_at_infinity(m *base.Module, l0 int32) int32

//go:linkname F_ecc_make_pub_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ecc_make_pub_ex
func F_ecc_make_pub_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_sign_hash github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_sign_hash
func F_wc_ecc_sign_hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_verify_hash_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_verify_hash_ex
func F_wc_ecc_verify_hash_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ecc_export_point_der github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_ecc_export_point_der
func F_wc_ecc_export_point_der(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_x963_ex2 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_ecc_import_x963_ex2
func F_wc_ecc_import_x963_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_ecc_import_x963_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ecc_import_x963_ex
func F_wc_ecc_import_x963_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_ecc_import_private_key_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_ecc_import_private_key_ex
func F_wc_ecc_import_private_key_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_ed25519_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_ed25519_make_key
func F_wc_ed25519_make_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_ed25519_sign_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_ed25519_sign_msg_ex
func F_wc_ed25519_sign_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_ed25519_verify_msg_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_verify_msg_ex
func F_wc_ed25519_verify_msg_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_wc_ed25519_check_key github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_check_key
func F_wc_ed25519_check_key(m *base.Module, l0 int32) int32

//go:linkname F_wc_ed25519_import_public github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_ed25519_import_public
func F_wc_ed25519_import_public(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ge_compress_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ge_compress_key
func F_ge_compress_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F_wc_HKDF_Extract_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_HKDF_Extract_ex
func F_wc_HKDF_Extract_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_AddErrorNode github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_AddErrorNode
func F_wc_AddErrorNode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_InitMd5_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitMd5_ex
func F_wc_InitMd5_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Transform_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Transform_1
func F_Transform_1(m *base.Module, l0 int32, l1 int32)

//go:linkname F_wolfSSL_Malloc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wolfSSL_Malloc
func F_wolfSSL_Malloc(m *base.Module, l0 int32) int32

//go:linkname F_wolfSSL_Free github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wolfSSL_Free
func F_wolfSSL_Free(m *base.Module, l0 int32)

//go:linkname F_wolfSSL_Realloc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wolfSSL_Realloc
func F_wolfSSL_Realloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_PKCS12_create_mac github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_PKCS12_create_mac
func F_wc_PKCS12_create_mac(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_wc_PKCS12_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_PKCS12_parse
func F_wc_PKCS12_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_PBKDF1_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_PBKDF1_ex
func F_wc_PBKDF1_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F_wc_PBKDF2_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_PBKDF2_ex
func F_wc_PBKDF2_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F_wc_PBKDF2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PBKDF2
func F_wc_PBKDF2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_PKCS12_PBKDF github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_PKCS12_PBKDF
func F_wc_PKCS12_PBKDF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_Hash_df github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_Hash_df
func F_Hash_df(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_FreeRng github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_FreeRng
func F_wc_FreeRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_InitRng
func F_wc_InitRng(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitRng_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_InitRng_ex
func F_wc_InitRng_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_RNG_GenerateBlock github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RNG_GenerateBlock
func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_Hash_DRBG_Generate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_Hash_DRBG_Generate
func F_Hash_DRBG_Generate(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_RsaPublicEncryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_RsaPublicEncryptEx
func F_RsaPublicEncryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32

//go:linkname F_RsaPrivateDecryptEx github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_RsaPrivateDecryptEx
func F_RsaPrivateDecryptEx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F_wc_RsaPSS_VerifyInline_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_RsaPSS_VerifyInline_ex
func F_wc_RsaPSS_VerifyInline_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_wc_RsaPSS_Sign github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_RsaPSS_Sign
func F_wc_RsaPSS_Sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_wc_CheckProbablePrime_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_wc_CheckProbablePrime_ex
func F_wc_CheckProbablePrime_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F_wc_InitSha224_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha224_ex
func F_wc_InitSha224_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Sha224Free github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Sha224Free
func F_wc_Sha224Free(m *base.Module, l0 int32)

//go:linkname F_wc_InitSha256 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha256
func F_wc_InitSha256(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_InitSha512_ex
func F_wc_InitSha512_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F_wc_InitSha384_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitSha384_ex
func F_wc_InitSha384_ex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_InitSha384 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha384
func F_wc_InitSha384(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_InitSha512_2
func F_wc_InitSha512_2(m *base.Module, l0 int32) int32

//go:linkname F_wc_InitSha512_3 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_InitSha512_3
func F_wc_InitSha512_3(m *base.Module, l0 int32) int32

//go:linkname F_wc_Poly1305SetKey github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Poly1305SetKey
func F_wc_Poly1305SetKey(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Poly1305Final github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_wc_Poly1305Final
func F_wc_Poly1305Final(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_Poly1305Update github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_wc_Poly1305Update
func F_wc_Poly1305Update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_Chacha_Process github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_Chacha_Process
func F_wc_Chacha_Process(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_wc_InitMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_wc_InitMutex
func F_wc_InitMutex(m *base.Module, l0 int32) int32

//go:linkname F_wc_strdup_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_wc_strdup_ex
func F_wc_strdup_ex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_wc_LockMutex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_LockMutex
func F_wc_LockMutex(m *base.Module, l0 int32) int32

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

//go:linkname F_wc_Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wc_Hash
func F_wc_Hash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_wc_Md5Hash github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_wc_Md5Hash
func F_wc_Md5Hash(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wc_PRF github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_wc_PRF
func F_wc_PRF(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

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

//go:linkname F_sp_copy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_copy
func F_sp_copy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_add github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_add
func F_sp_add(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_div_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_div_2
func F_sp_div_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__sp_mod github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__sp_mod
func F__sp_mod(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_exptmod_ex github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_exptmod_ex
func F_sp_exptmod_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_sp_unsigned_bin_size github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_unsigned_bin_size
func F_sp_unsigned_bin_size(m *base.Module, l0 int32) int32

//go:linkname F_sp_to_unsigned_bin github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_sp_to_unsigned_bin
func F_sp_to_unsigned_bin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_tohex github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_tohex
func F_sp_tohex(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_todecimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_todecimal
func F_sp_todecimal(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_sp_radix_size github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_radix_size
func F_sp_radix_size(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_sp_2048_sqr_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_sp_2048_sqr_72
func F_sp_2048_sqr_72(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_2048_mont_reduce_72 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_2048_mont_reduce_72
func F_sp_2048_mont_reduce_72(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F_sp_2048_mod_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_2048_mod_36
func F_sp_2048_mod_36(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_2048_mont_reduce_36 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_2048_mont_reduce_36
func F_sp_2048_mont_reduce_36(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_sqr_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_4096_sqr_162
func F_sp_4096_sqr_162(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_4096_mod_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mod_162
func F_sp_4096_mod_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mul_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_sp_4096_mul_162
func F_sp_4096_mul_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_mont_reduce_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_sp_4096_mont_reduce_162
func F_sp_4096_mont_reduce_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_add_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_sp_4096_add_81
func F_sp_4096_add_81(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_sqr_81 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sqr_81
func F_sp_4096_sqr_81(m *base.Module, l0 int32, l1 int32)

//go:linkname F_sp_4096_sub_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_sp_4096_sub_162
func F_sp_4096_sub_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_sp_4096_add_162 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_sp_4096_add_162
func F_sp_4096_add_162(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___cxa_atexit github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F___cxa_atexit
func F___cxa_atexit(m *base.Module, l0 int32)

//go:linkname F_my_bitmap_free github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_bitmap_free
func F_my_bitmap_free(m *base.Module, l0 int32)

//go:linkname F_bitmap_is_subset github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_bitmap_is_subset
func F_bitmap_is_subset(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_read_keyname_chr github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_read_keyname_chr
func F_json_read_keyname_chr(m *base.Module, l0 int32) int32

//go:linkname F_json_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_read_value
func F_json_read_value(m *base.Module, l0 int32) int32

//go:linkname F_json_path_setup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_path_setup
func F_json_path_setup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_skip_to_level github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_skip_to_level
func F_json_skip_to_level(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_skip_level_and_count github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_json_skip_level_and_count
func F_json_skip_level_and_count(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_key_matches github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_json_key_matches
func F_json_key_matches(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_json_find_path github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_json_find_path
func F_json_find_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_json_unescape github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_json_unescape
func F_json_unescape(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_json_string_compare github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_json_string_compare
func F_json_string_compare(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_smart_read_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_smart_read_value
func F_smart_read_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_skip_str_constant github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_skip_str_constant
func F_skip_str_constant(m *base.Module, l0 int32) int32

//go:linkname F_strrchr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_strrchr
func F_strrchr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_printf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_printf
func F_printf(m *base.Module, l0 int32, l1 int32)

//go:linkname F_fn_format github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_fn_format
func F_fn_format(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_my_fclose github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_fclose
func F_my_fclose(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_getopt_init_one_value github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_my_getopt_init_one_value
func F_my_getopt_init_one_value(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F_getopt_ull_limit_value github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_getopt_ull_limit_value
func F_getopt_ull_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64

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

//go:linkname F_list_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_list_delete
func F_list_delete(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_init_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_init_tree
func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F_delete_tree github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_delete_tree
func F_delete_tree(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_delete_tree_element github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_delete_tree_element
func F_delete_tree_element(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tree_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_tree_insert
func F_tree_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_tree_delete
func F_tree_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_tree_search github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_search
func F_tree_search(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_tree_search_key github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_tree_search_key
func F_tree_search_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_tree_walk github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_tree_walk
func F_tree_walk(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_flush_key_blocks github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_flush_key_blocks
func F_flush_key_blocks(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_init_simple_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_init_simple_key_cache
func F_init_simple_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__mi_fetch_keypage
func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname F_ha_key_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_ha_key_cmp
func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__mi_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__mi_check_index
func F__mi_check_index(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F_mi_unique_comp github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_unique_comp
func F_mi_unique_comp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__mi_get_block_info github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__mi_get_block_info
func F__mi_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_getpid github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_getpid
func F_getpid(m *base.Module) int32

//go:linkname F_my_create github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_my_create
func F_my_create(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_my_qsort2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_my_qsort2
func F_my_qsort2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ftb_climb_the_tree_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ftb_climb_the_tree_1
func F__ftb_climb_the_tree_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ft2_search_no_lock_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ft2_search_no_lock_1
func F__ft2_search_no_lock_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_ft_boolean_find_relevance github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_ft_boolean_find_relevance
func F_ft_boolean_find_relevance(m *base.Module, l0 int32, l1 int32, l2 int32) float32

//go:linkname F_mi_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_lock_database
func F_mi_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_readinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_readinfo
func F__mi_readinfo(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__mi_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__mi_writeinfo
func F__mi_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__mi_decrement_open_count github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__mi_decrement_open_count
func F__mi_decrement_open_count(m *base.Module, l0 int32)

//go:linkname F_mi_report_error github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_report_error
func F_mi_report_error(m *base.Module, l0 int32, l1 int32)

//go:linkname F_mi_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_mi_extra
func F_mi_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_thr_multi_unlock github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_thr_multi_unlock
func F_thr_multi_unlock(m *base.Module, l0 int32, l1 int32)

//go:linkname F_rtree_insert_level github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_rtree_insert_level
func F_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_crc32_z github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_crc32_z
func F_crc32_z(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_open github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_open
func F_mi_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_state_info_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_state_info_write
func F_mi_state_info_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_rename github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_my_rename
func F_my_rename(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_b_seek github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_b_seek
func F_my_b_seek(m *base.Module, l0 int32, l1 int64)

//go:linkname F_merge_buffers_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_merge_buffers_1
func F_merge_buffers_1(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_my_create_with_symlink github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_create_with_symlink
func F_my_create_with_symlink(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_chk_index_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_chk_index_1
func F_chk_index_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_mi_rrnd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_rrnd
func F_mi_rrnd(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_mi_assign_to_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mi_assign_to_key_cache
func F_mi_assign_to_key_cache(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mi_update github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mi_update
func F_mi_update(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mi_records_in_range github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mi_records_in_range
func F_mi_records_in_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64

//go:linkname F__ZNSt3__212__next_primeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__212__next_primeEm
func F__ZNSt3__212__next_primeEm(m *base.Module, l0 int32) int32

//go:linkname F_mi_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mi_check_print_error
func F_mi_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv
func F__ZL18mi_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9ha_myisam4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9ha_myisam4infoEj
func F__ZN9ha_myisam4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD11clear_errorEb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD11clear_errorEb
func F__ZN3THD11clear_errorEb(m *base.Module, l0 int32)

//go:linkname F_recursive_free github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_recursive_free
func F_recursive_free(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_dynarray_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_lf_dynarray_iterate
func F_lf_dynarray_iterate(m *base.Module, l0 int32, l1 int32)

//go:linkname F_lf_pinbox_get_pins github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_lf_pinbox_get_pins
func F_lf_pinbox_get_pins(m *base.Module, l0 int32) int32

//go:linkname F_lf_hash_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_destroy
func F_lf_hash_destroy(m *base.Module, l0 int32)

//go:linkname F_lf_hash_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_lf_hash_insert
func F_lf_hash_insert(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_lf_hash_search_using_hash_value github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_lf_hash_search_using_hash_value
func F_lf_hash_search_using_hash_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_lf_hash_iterate github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_lf_hash_iterate
func F_lf_hash_iterate(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_ft_linearize github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_ft_linearize
func F_maria_ft_linearize(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_ft_get_word github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_ft_get_word
func F_maria_ft_get_word(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_maria_ft_parse_init github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ft_parse_init
func F_maria_ft_parse_init(m *base.Module, l0 int32, l1 int32)

//go:linkname F_maria_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_ft_parse
func F_maria_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_maria_ftparser_call_initializer github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_ftparser_call_initializer
func F_maria_ftparser_call_initializer(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_trnman_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_trnman_destroy
func F_trnman_destroy(m *base.Module)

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

//go:linkname F_maria_close github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_maria_close
func F_maria_close(m *base.Module, l0 int32) int32

//go:linkname F__ma_setup_live_state github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_setup_live_state
func F__ma_setup_live_state(m *base.Module, l0 int32) int32

//go:linkname F__ma_reset_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_reset_state
func F__ma_reset_state(m *base.Module, l0 int32)

//go:linkname F_ma_control_file_write_and_force github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_ma_control_file_write_and_force
func F_ma_control_file_write_and_force(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_eprint github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_eprint
func F_eprint(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_ma_service_thread_control_end github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_ma_service_thread_control_end
func F_ma_service_thread_control_end(m *base.Module, l0 int32)

//go:linkname F__ma_bitmap_set github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_bitmap_set
func F__ma_bitmap_set(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ma_fetch_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_fetch_keypage
func F__ma_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_write_keypage github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_write_keypage
func F__ma_write_keypage(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_new github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_new
func F__ma_new(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname F__ma_check_index github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_check_index
func F__ma_check_index(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_search_no_save github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_search_no_save
func F__ma_search_no_save(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__ma_row_pos_from_key github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_row_pos_from_key
func F__ma_row_pos_from_key(m *base.Module, l0 int32) int64

//go:linkname F__ma_kpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_kpointer
func F__ma_kpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_rec_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pos
func F__ma_rec_pos(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F__ma_dpointer github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_dpointer
func F__ma_dpointer(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ma_get_last_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_get_last_key
func F__ma_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_search_next github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_search_next
func F__ma_search_next(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ma_search_first github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ma_search_first
func F__ma_search_first(m *base.Module, l0 int32, l1 int32, l2 int64) int32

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

//go:linkname F__ma_ft_parse github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_ft_parse
func F__ma_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ma_ft_store github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ma_ft_store
func F__ma_ft_store(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ft_erase github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_ft_erase
func F__ma_ft_erase(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ft_add github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ft_add
func F__ma_ft_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ft_del github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_ft_del
func F__ma_ft_del(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ma_ck_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_ck_write
func F__ma_ck_write(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_w_search_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_w_search_2
func F_w_search_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_enlarge_root github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_enlarge_root
func F__ma_enlarge_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_write_undo_key_insert github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_write_undo_key_insert
func F__ma_write_undo_key_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ma_ck_real_write_btree github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_ck_real_write_btree
func F__ma_ck_real_write_btree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_find_half_pos github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_find_half_pos
func F__ma_find_half_pos(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rtree_find_req github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rtree_find_req
func F_maria_rtree_find_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_maria_rtree_get_req github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_rtree_get_req
func F_maria_rtree_get_req(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ma_log_prefix github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_log_prefix
func F__ma_log_prefix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_log_suffix github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_log_suffix
func F__ma_log_suffix(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_log_add github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_log_add
func F__ma_log_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ma_apply_undo_key_delete github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_apply_undo_key_delete
func F__ma_apply_undo_key_delete(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_maria_delete_all_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_delete_all_rows
func F_maria_delete_all_rows(m *base.Module, l0 int32) int32

//go:linkname F_extend_area_on_page github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_extend_area_on_page
func F_extend_area_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ma_read_block_record github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_read_block_record
func F__ma_read_block_record(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F_extend_directory github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_extend_directory
func F_extend_directory(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F_translog_read_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_read_record
func F_translog_read_record(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_translog_buffer_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_translog_buffer_flush
func F_translog_buffer_flush(m *base.Module, l0 int32) int32

//go:linkname F_translog_write_record github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_write_record
func F_translog_write_record(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_translog_flush github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_translog_flush
func F_translog_flush(m *base.Module, l0 int64) int32

//go:linkname F_translog_sync_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_translog_sync_files
func F_translog_sync_files(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_update_state_lsns_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_update_state_lsns_sub
func F__ma_update_state_lsns_sub(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ma_initialize_data_file github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_initialize_data_file
func F__ma_initialize_data_file(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_maria_lock_database github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_lock_database
func F_maria_lock_database(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_writeinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_writeinfo
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ma_mark_file_changed github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ma_mark_file_changed
func F__ma_mark_file_changed(m *base.Module, l0 int32) int32

//go:linkname F__ma_mark_file_crashed github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_mark_file_crashed
func F__ma_mark_file_crashed(m *base.Module, l0 int32)

//go:linkname F_maria_open github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_maria_open
func F_maria_open(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_rec_pack github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ma_rec_pack
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_write_part_record github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ma_write_part_record
func F__ma_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ma_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_make_key
func F__ma_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32

//go:linkname F_ma_check_index_cond_real github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_ma_check_index_cond_real
func F_ma_check_index_cond_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_extra github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_maria_extra
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_flush_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ma_flush_table_files
func F__ma_flush_table_files(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_maria_status github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_maria_status
func F_maria_status(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname F_ma_checkpoint_end github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ma_checkpoint_end
func F_ma_checkpoint_end(m *base.Module)

//go:linkname F_maria_delete_table_files github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_delete_table_files
func F_maria_delete_table_files(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_mkdir github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_mkdir
func F_my_mkdir(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_prepare_table_for_close github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_prepare_table_for_close
func F_prepare_table_for_close(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ma_tmp_disable_logging_for_table github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ma_tmp_disable_logging_for_table
func F__ma_tmp_disable_logging_for_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F_get_MARIA_HA_from_REDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_REDO_record
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32

//go:linkname F_get_MARIA_HA_from_UNDO_record github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_get_MARIA_HA_from_UNDO_record
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32

//go:linkname F_maria_rprev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_maria_rprev
func F_maria_rprev(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_maria_rlast github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_maria_rlast
func F_maria_rlast(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ftb_climb_the_tree_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ftb_climb_the_tree_2
func F__ftb_climb_the_tree_2(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ma_check_print_error github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ma_check_print_error
func F__ma_check_print_error(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPjLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPjLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb
func F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPjLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_rw_pr_destroy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_rw_pr_destroy
func F_rw_pr_destroy(m *base.Module, l0 int32)

//go:linkname F_gettimeofday github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_gettimeofday
func F_gettimeofday(m *base.Module, l0 int32) int32

//go:linkname F_my_timer_microseconds github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_timer_microseconds
func F_my_timer_microseconds(m *base.Module) int64

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE25__emplace_unique_key_argsIS5_JRKNS_4pairIKS5_S8_EEEEENSM_INS_15__hash_iteratorIPNS_11__hash_nodeIS9_PvEEEEbEERKT_DpOT0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE25__emplace_unique_key_argsIS5_JRKNS_4pairIKS5_S8_EEEEENSM_INS_15__hash_iteratorIPNS_11__hash_nodeIS9_PvEEEEbEERKT_DpOT0_
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE25__emplace_unique_key_argsIS5_JRKNS_4pairIKS5_S8_EEEEENSM_INS_15__hash_iteratorIPNS_11__hash_nodeIS9_PvEEEEbEERKT_DpOT0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__current_thd github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__current_thd
func F__current_thd(m *base.Module) int32

//go:linkname F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_
func F__ZN3THD15raise_conditionEjPKcN21Sql_state_errno_level18enum_warning_levelES1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL8clean_upbb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL8clean_upbb
func F__ZL8clean_upbb(m *base.Module, l0 int32)

//go:linkname F__ZL21emb_read_query_resultP8st_mysql github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21emb_read_query_resultP8st_mysql
func F__ZL21emb_read_query_resultP8st_mysql(m *base.Module, l0 int32) int32

//go:linkname F__ZL16create_spike_thdmb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL16create_spike_thdmb
func F__ZL16create_spike_thdmb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Protocol5writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Protocol5writeEv
func F__ZN8Protocol5writeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Protocol_text18prepare_for_resendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Protocol_text18prepare_for_resendEv
func F__ZN13Protocol_text18prepare_for_resendEv(m *base.Module, l0 int32)

//go:linkname F__ZN16Item_basic_valueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_basic_valueD2Ev
func F__ZN16Item_basic_valueD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm
func F__ZNSt3__212__hash_tableINS_17__hash_value_typeINS_17basic_string_viewIcNS_11char_traitsIcEEEEKN9Info_file6Mem_fnEEENS_22__unordered_map_hasherIS5_S9_NS_4hashIS5_EENS_8equal_toIS5_EELb1EEENS_21__unordered_map_equalIS5_S9_SE_SC_Lb1EEENS_9allocatorIS9_EEE11__do_rehashILb1EEEvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F_add_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_add_entry
func F_add_entry(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F_setsockopt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_setsockopt
func F_setsockopt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F_vio_socket_connect github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_vio_socket_connect
func F_vio_socket_connect(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_vio_new github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_vio_new
func F_vio_new(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_calc_days_in_year github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_calc_days_in_year
func F_calc_days_in_year(m *base.Module, l0 int32) int32

//go:linkname F_check_date github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_check_date
func F_check_date(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F_str_to_datetime_or_date_body github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_str_to_datetime_or_date_body
func F_str_to_datetime_or_date_body(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_str_to_DDhhmmssff_internal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_str_to_DDhhmmssff_internal
func F_str_to_DDhhmmssff_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F_fmt_usec github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_fmt_usec
func F_fmt_usec(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_number_to_datetime_or_date github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_datetime_or_date
func F_number_to_datetime_or_date(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64

//go:linkname F_number_to_time_only github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_number_to_time_only
func F_number_to_time_only(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_mysql_server_init github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_server_init
func F_mysql_server_init(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mysql_query github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_mysql_query
func F_mysql_query(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_getaddrinfo github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_getaddrinfo
func F_getaddrinfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_set_mysql_extended_error github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_set_mysql_extended_error
func F_set_mysql_extended_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_cli_safe_read_reallen github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_cli_safe_read_reallen
func F_cli_safe_read_reallen(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_free_rows github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_free_rows
func F_free_rows(m *base.Module, l0 int32)

//go:linkname F_mysql_close github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_mysql_close
func F_mysql_close(m *base.Module, l0 int32)

//go:linkname F_free_old_query github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_free_old_query
func F_free_old_query(m *base.Module, l0 int32)

//go:linkname F_mysql_free_result github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_free_result
func F_mysql_free_result(m *base.Module, l0 int32)

//go:linkname F_mysql_read_default_options github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mysql_read_default_options
func F_mysql_read_default_options(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_mysql_init_character_set github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_mysql_init_character_set
func F_mysql_init_character_set(m *base.Module, l0 int32) int32

//go:linkname F_mysql_select_db github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_mysql_select_db
func F_mysql_select_db(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_mysql_real_query github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_real_query
func F_mysql_real_query(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_close_free_options github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_mysql_close_free_options
func F_mysql_close_free_options(m *base.Module, l0 int32)

//go:linkname F_mysql_options github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_mysql_options
func F_mysql_options(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_mysql_client_find_plugin github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_client_find_plugin
func F_mysql_client_find_plugin(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_my_make_scrambled_password_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_make_scrambled_password_1
func F_my_make_scrambled_password_1(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F_decimal2double github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_decimal2double
func F_decimal2double(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_double2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_double2decimal
func F_double2decimal(m *base.Module, l0 float64, l1 int32) int32

//go:linkname F_longlong2decimal github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_longlong2decimal
func F_longlong2decimal(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F_do_sub github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_do_sub
func F_do_sub(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m
func F__ZNK12Value_source26Converter_string_to_number25check_edom_and_truncationEP3THDNS_11Warn_filterEPKcPK15charset_info_stS5_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim
func F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK5Field11set_warningEji github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field11set_warningEji
func F__ZNK5Field11set_warningEji(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK5Field8set_noteEji github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK5Field8set_noteEji
func F__ZNK5Field8set_noteEji(m *base.Module, l0 int32)

//go:linkname F__ZN5Field4sendEP8Protocol github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5Field4sendEP8Protocol
func F__ZN5Field4sendEP8Protocol(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t
func F__ZN9Field_num25send_numeric_zerofill_strEP13Protocol_text20protocol_send_type_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5Field15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field15make_send_fieldEP10Send_field
func F__ZN5Field15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5Field24convert_decimal2longlongEPK10my_decimalbPi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5Field24convert_decimal2longlongEPK10my_decimalbPi
func F__ZN5Field24convert_decimal2longlongEPK10my_decimalbPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname F__ZN17Field_vers_trx_id8get_dateEP13st_mysql_time11date_mode_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN17Field_vers_trx_id8get_dateEP13st_mysql_time11date_mode_ty
func F__ZN17Field_vers_trx_id8get_dateEP13st_mysql_time11date_mode_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE
func F__ZN4Time31valid_MYSQL_TIME_to_valid_valueEP3THDPiNS_7OptionsE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5Field11set_defaultEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5Field11set_defaultEv
func F__ZN5Field11set_defaultEv(m *base.Module, l0 int32) int32

//go:linkname F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE
func F__Z24create_virtual_tmp_tableP3THDR4ListI16Spvar_definitionE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi
func F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN13Field_longstr24report_if_important_dataEPKcS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13Field_longstr24report_if_important_dataEPKcS1_b
func F__ZN13Field_longstr24report_if_important_dataEPKcS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Field_longstr15make_send_fieldEP10Send_field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13Field_longstr15make_send_fieldEP10Send_field
func F__ZN13Field_longstr15make_send_fieldEP10Send_field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK12Field_string12type_handlerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK12Field_string12type_handlerEv
func F__ZNK12Field_string12type_handlerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK12Field_string8sql_typeER6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Field_string8sql_typeER6String
func F__ZNK12Field_string8sql_typeER6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm
func F__ZN13Field_longstr8compressEPcjPKcjjPjPK15charset_info_stm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN17Column_definition18fix_attributes_intEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Column_definition18fix_attributes_intEj
func F__ZN17Column_definition18fix_attributes_intEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Column_definitionC2EP3THDP5FieldS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Column_definitionC2EP3THDP5FieldS3_
func F__ZN17Column_definitionC2EP3THDP5FieldS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN10Send_fieldC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Send_fieldC2EP3THDP4Item
func F__ZN10Send_fieldC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility
func F__ZNK5Field30raise_note_cannot_use_key_partEP3THDjjRK25st_mysql_const_lex_stringPK15charset_info_stP4Item23Data_type_compatibility(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh
func F__ZN5Field34validate_value_in_record_with_warnEP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string
func F__ZN5Field13val_str_nopadEP11st_mem_rootP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z34set_field_to_null_with_conversionsP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34set_field_to_null_with_conversionsP5Fieldb
func F__Z34set_field_to_null_with_conversionsP5Fieldb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Copy_field3setEP5FieldS1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Copy_field3setEP5FieldS1_b
func F__ZN10Copy_field3setEP5FieldS1_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK5Field23get_identical_copy_funcEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK5Field23get_identical_copy_funcEv
func F__ZNK5Field23get_identical_copy_funcEv(m *base.Module, l0 int32) int32

//go:linkname F__Z10field_convP5FieldS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z10field_convP5FieldS0_
func F__Z10field_convP5FieldS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateInit2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_inflateInit2_
func F_inflateInit2_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflate github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_inflate
func F_inflate(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_inflateEnd github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_inflateEnd
func F_inflateEnd(m *base.Module, l0 int32) int32

//go:linkname F_log2 github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_log2
func F_log2(m *base.Module, l0 float64) float64

//go:linkname F__ZN10Sort_costs21compute_pq_sort_costsEP10Sort_paramymb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Sort_costs21compute_pq_sort_costsEP10Sort_paramymb
func F__ZN10Sort_costs21compute_pq_sort_costsEP10Sort_paramymb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32)

//go:linkname F__ZN15Filesort_buffer16free_sort_bufferEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Filesort_buffer16free_sort_bufferEv
func F__ZN15Filesort_buffer16free_sort_bufferEv(m *base.Module, l0 int32)

//go:linkname F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy
func F__Z8filesortP3THDP5TABLEP8FilesortP16Filesort_trackerP4JOINy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32

//go:linkname F__ZN9SORT_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9SORT_INFOD2Ev
func F__ZN9SORT_INFOD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD17send_kill_messageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17send_kill_messageEv
func F__ZN3THD17send_kill_messageEv(m *base.Module, l0 int32)

//go:linkname F__ZN8Filesort7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Filesort7cleanupEv
func F__ZN8Filesort7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZL10my_b_writeP11st_io_cachePKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10my_b_writeP11st_io_cachePKhm
func F__ZL10my_b_writeP11st_io_cachePKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st
func F__ZNK15SORT_FIELD_ATTR16pack_sort_stringEPhPK13Binary_stringPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ha_partition13read_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12ha_partition13read_par_fileEPKc
func F__ZN12ha_partition13read_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partitionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ha_partitionD2Ev
func F__ZN12ha_partitionD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN12ha_partition18re_create_par_fileEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition18re_create_par_fileEPKc
func F__ZN12ha_partition18re_create_par_fileEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition19get_def_part_engineEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ha_partition19get_def_part_engineEPKc
func F__ZN12ha_partition19get_def_part_engineEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj
func F__ZN12ha_partition21handle_opt_partitionsEP3THDP15st_ha_check_optj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN12ha_partition4infoEj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ha_partition4infoEj
func F__ZN12ha_partition4infoEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition15handle_pre_scanEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition15handle_pre_scanEbb
func F__ZN12ha_partition15handle_pre_scanEbb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb
func F__ZN12ha_partition36handle_unordered_scan_next_partitionEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb
func F__ZN12ha_partition10swap_blobsEPhPP20Ordered_blob_storageb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12ha_partition21handle_unordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ha_partition21handle_unordered_nextEPhb
func F__ZN12ha_partition21handle_unordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition19handle_ordered_nextEPhb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition19handle_ordered_nextEPhb
func F__ZN12ha_partition19handle_ordered_nextEPhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ha_partition17return_top_recordEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN12ha_partition17return_top_recordEPh
func F__ZN12ha_partition17return_top_recordEPh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE
func F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_wild_compare github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_wild_compare
func F_wild_compare(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z14ha_lock_engineP3THDPK10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14ha_lock_engineP3THDPK10handlerton
func F__Z14ha_lock_engineP3THDPK10handlerton(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton
func F__Z15get_new_handlerP11TABLE_SHAREP11st_mem_rootP10handlerton(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z28ha_commit_checkpoint_requestPvPFvS_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z28ha_commit_checkpoint_requestPvPFvS_E
func F__Z28ha_commit_checkpoint_requestPvPFvS_E(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15ha_commit_transP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15ha_commit_transP3THDb
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z27commit_checkpoint_notify_haPv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z27commit_checkpoint_notify_haPv
func F__Z27commit_checkpoint_notify_haPv(m *base.Module, l0 int32)

//go:linkname F__Z20ha_release_savepointP3THDP12st_savepoint github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20ha_release_savepointP3THDP12st_savepoint
func F__Z20ha_release_savepointP3THDP12st_savepoint(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE
func F__ZN7handler7ha_openEP5TABLEPKcijP11st_mem_rootP4ListI6StringE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK7handler6ha_thdEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK7handler6ha_thdEv
func F__ZNK7handler6ha_thdEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler16ha_external_lockEP3THDi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler16ha_external_lockEP3THDi
func F__ZN7handler16ha_external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler10index_typeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler10index_typeEj
func F__ZN7handler10index_typeEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler8ha_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler8ha_closeEv
func F__ZN7handler8ha_closeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11ha_rnd_nextEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler11ha_rnd_nextEPh
func F__ZN7handler11ha_rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler13ha_index_initEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler13ha_index_initEjb
func F__ZN7handler13ha_index_initEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function
func F__ZN7handler17ha_index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function
func F__ZN7handler21ha_index_read_idx_mapEPhjPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7handler13ha_index_prevEPh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_index_prevEPh
func F__ZN7handler13ha_index_prevEPh(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN13Binary_string5c_ptrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string5c_ptrEv
func F__ZN13Binary_string5c_ptrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler11get_dup_keyEi github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler11get_dup_keyEi
func F__ZN7handler11get_dup_keyEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7handler18ha_bulk_update_rowEPKhS1_Py github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18ha_bulk_update_rowEPKhS1_Py
func F__ZN7handler18ha_bulk_update_rowEPKhS1_Py(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler18ha_delete_all_rowsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler18ha_delete_all_rowsEv
func F__ZN7handler18ha_delete_all_rowsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler15ha_rename_tableEPKcS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7handler15ha_rename_tableEPKcS1_
func F__ZN7handler15ha_rename_tableEPKcS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21ha_enable_transactionP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21ha_enable_transactionP3THDb
func F__Z21ha_enable_transactionP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_ha_init_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_ha_init_key_cache
func F_ha_init_key_cache(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19ha_resize_key_cacheP12st_key_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19ha_resize_key_cacheP12st_key_cache
func F__Z19ha_resize_key_cacheP12st_key_cache(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation
func F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7handler8ha_resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7handler8ha_resetEv
func F__ZN7handler8ha_resetEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7handler18prepare_for_modifyEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7handler18prepare_for_modifyEbb
func F__ZN7handler18prepare_for_modifyEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler13ha_update_rowEPKhS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7handler13ha_update_rowEPKhS1_
func F__ZN7handler13ha_update_rowEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler21ha_direct_update_rowsEPyS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7handler21ha_direct_update_rowsEPyS0_
func F__ZN7handler21ha_direct_update_rowsEPyS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7handler21ha_direct_delete_rowsEPy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7handler21ha_direct_delete_rowsEPy
func F__ZN7handler21ha_direct_delete_rowsEPy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__pcre2_compile_class_not_nested_8 github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__pcre2_compile_class_not_nested_8
func F__pcre2_compile_class_not_nested_8(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F_compile_eclass_nested github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_compile_eclass_nested
func F_compile_eclass_nested(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_init_dynamic_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_init_dynamic_string
func F_init_dynamic_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_dynstr_free github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_dynstr_free
func F_dynstr_free(m *base.Module, l0 int32)

//go:linkname F_data_store github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_data_store
func F_data_store(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonERK25st_mysql_const_lex_stringPP4Itemjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD
func F__ZN9Item_func35convert_const_compared_to_int_fieldEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type
func F__ZN9Item_func46aggregate_args2_for_comparison_with_conversionEP3THDP30Type_handler_hybrid_field_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args
func F__ZN14Item_bool_func31raise_note_if_key_become_unusedEP3THDRK9Item_args(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Json_writer_objectD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_objectD2Ev
func F__ZN18Json_writer_objectD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Item_cond13neg_argumentsEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_cond13neg_argumentsEP3THD
func F__ZN9Item_cond13neg_argumentsEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Regexp_processor_pcre7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21Regexp_processor_pcre7cleanupEv
func F__ZN21Regexp_processor_pcre7cleanupEv(m *base.Module, l0 int32)

//go:linkname F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti
func F__ZN21Regexp_processor_pcre4initEPK15charset_info_sti(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Regexp_processor_pcre17convert_if_neededEP6StringS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21Regexp_processor_pcre17convert_if_neededEP6StringS1_
func F__ZN21Regexp_processor_pcre17convert_if_neededEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre7compileEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre7compileEP4Itemb
func F__ZN21Regexp_processor_pcre7compileEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre4execEPKcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcre4execEPKcmm
func F__ZN21Regexp_processor_pcre4execEPKcmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_
func F__ZN21Regexp_processor_pcre9fix_ownerEP9Item_funcP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb
func F__ZN10Item_equal15merge_into_listEP3THDP4ListIS_Ebb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN10Item_equal4sortEPFiP4ItemS1_PvES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_equal4sortEPFiP4ItemS1_PvES2_
func F__ZN10Item_equal4sortEPFiP4ItemS1_PvES2_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Regexp_processor_pcreD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Regexp_processor_pcreD2Ev
func F__ZN21Regexp_processor_pcreD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN4Item18save_date_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item18save_date_in_fieldEP5Fieldb
func F__ZN4Item18save_date_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4ItemC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4ItemC2EP3THD
func F__ZN4ItemC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence
func F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4Item14set_expr_cacheEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4Item14set_expr_cacheEP3THD
func F__ZN4Item14set_expr_cacheEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string
func F__ZNK4Item33check_type_general_purpose_stringERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string
func F__ZNK4Item26check_type_can_return_realERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string
func F__ZNK4Item25check_type_can_return_strERK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st
func F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t
func F__ZN4Item20get_date_from_stringEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_
func F__ZN16Item_sp_variable20fix_fields_from_itemEP3THDPP4ItemPKS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK12Item_splocal12get_variableEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Item_splocal12get_variableEP11sp_rcontext
func F__ZNK12Item_splocal12get_variableEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t
func F__ZN11DTCollation9aggregateERKS_j17enum_repertoire_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL17my_coll_agg_errorPP4ItemjPKci github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17my_coll_agg_errorPP4ItemjPKci
func F__ZL17my_coll_agg_errorPP4ItemjPKci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE
func F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN7Item_sp7executeEP3THDPbPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7Item_sp7executeEP3THDPbPP4Itemj
func F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN7Item_sp12execute_implEP3THDPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7Item_sp12execute_implEP3THDPP4Itemj
func F__ZN7Item_sp12execute_implEP3THDPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table
func F__ZN9Item_args23add_array_of_item_fieldEP3THDRK17Virtual_tmp_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_fieldC2EP3THDP5Field
func F__ZN10Item_fieldC2EP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field
func F__ZN10Item_fieldC2EP3THDP23Name_resolution_contextP5Field(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Item_field8val_realEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10Item_field8val_realEv
func F__ZN10Item_field8val_realEv(m *base.Module, l0 int32) float64

//go:linkname F__ZN10Item_field17val_native_resultEP3THDP6Native github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10Item_field17val_native_resultEP3THDP6Native
func F__ZN10Item_field17val_native_resultEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10Item_field11save_resultEP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field11save_resultEP5Field
func F__ZN10Item_field11save_resultEP5Field(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10Item_field14val_int_resultEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10Item_field14val_int_resultEv
func F__ZN10Item_field14val_int_resultEv(m *base.Module, l0 int32) int64

//go:linkname F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_
func F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param11sync_clonesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10Item_param11sync_clonesEv
func F__ZN10Item_param11sync_clonesEv(m *base.Module, l0 int32)

//go:linkname F__ZNK10Item_param16can_return_valueEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK10Item_param16can_return_valueEv
func F__ZNK10Item_param16can_return_valueEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10Item_param17convert_str_valueEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_param17convert_str_valueEP3THD
func F__ZN10Item_param17convert_str_valueEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Item_param14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Item_param14append_for_logEP3THDP6String
func F__ZN10Item_param14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj
func F__ZN22String_copier_for_item14copy_with_warnEPK15charset_info_stP6StringS2_PKcjj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN4Item17save_str_in_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN4Item17save_str_in_fieldEP5Fieldb
func F__ZN4Item17save_str_in_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string10append_hexEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13Binary_string10append_hexEPKcj
func F__ZN13Binary_string10append_hexEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_date_literalC2EP3THDPK4Date github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_date_literalC2EP3THDPK4Date
func F__ZN17Item_date_literalC2EP3THDPK4Date(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_
func F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN8Item_ref14set_propertiesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Item_ref14set_propertiesEv
func F__ZN8Item_ref14set_propertiesEv(m *base.Module, l0 int32)

//go:linkname F__ZN18Item_cache_wrapper12init_trackerEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_cache_wrapper12init_trackerEP11st_mem_root
func F__ZN18Item_cache_wrapper12init_trackerEP11st_mem_root(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info
func F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD
func F__ZNK33Timestamp_or_zero_datetime_native11to_datetimeEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Item_funcC2EP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_funcC2EP3THDR4ListI4ItemE
func F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E
func F__ZL26create_func_dyncol_prepareP3THDPP21st_dyncall_create_defR4ListIS1_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_
func F__ZN24Item_func_regexp_replaceC2EP3THDP4ItemS3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE
func F__ZN9Item_args13set_argumentsEP3THDR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK9Item_func36check_argument_types_can_return_boolEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK9Item_func36check_argument_types_can_return_boolEjj
func F__ZNK9Item_func36check_argument_types_can_return_boolEjj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK9Item_func35check_argument_types_can_return_intEjj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK9Item_func35check_argument_types_can_return_intEjj
func F__ZNK9Item_func35check_argument_types_can_return_intEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func10fix_fieldsEP3THDPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Item_func10fix_fieldsEP3THDPP4Item
func F__ZN9Item_func10fix_fieldsEP3THDPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_
func F__ZN9Item_func9transformEP3THDM4ItemFPS2_S1_PhES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv
func F__ZNK9Item_args32value_depends_on_sql_mode_bit_orEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN9Item_func22raise_numeric_overflowEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Item_func22raise_numeric_overflowEPKc
func F__ZN9Item_func22raise_numeric_overflowEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb
func F__Z12get_variableP7st_hashP25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st
func F__Z11update_hashP14user_var_entrybPvmPK12Type_handlerPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK14user_var_entry7val_strEPbP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK14user_var_entry7val_strEPbP6Stringj
func F__ZNK14user_var_entry7val_strEPbP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN22Item_func_set_user_var5checkEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN22Item_func_set_user_var5checkEb
func F__ZN22Item_func_set_user_var5checkEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEXD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEXD2Ev
func F__ZN3LEXD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z19fix_rownum_pointersP3THDP13st_select_lexPy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19fix_rownum_pointersP3THDP13st_select_lexPy
func F__Z19fix_rownum_pointersP3THDP13st_select_lexPy(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15LEX_MASTER_INFOD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15LEX_MASTER_INFOD2Ev
func F__ZN15LEX_MASTER_INFOD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_
func F__ZN28Item_func_latlongfromgeohash14decode_geohashEP6StringPdS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN29Item_func_spatial_precise_relD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN29Item_func_spatial_precise_relD2Ev
func F__ZN29Item_func_spatial_precise_relD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZSt17__throw_bad_allocv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZSt17__throw_bad_allocv
func F__ZSt17__throw_bad_allocv(m *base.Module)

//go:linkname F__ZNSt3__28ios_baseD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__28ios_baseD2Ev
func F__ZNSt3__28ios_baseD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__28ios_base5clearEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__28ios_base5clearEj
func F__ZNSt3__28ios_base5clearEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__211__call_onceERVmPvPFvS2_E github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__211__call_onceERVmPvPFvS2_E
func F__ZNSt3__211__call_onceERVmPvPFvS2_E(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F___newlocale github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F___newlocale
func F___newlocale(m *base.Module, l0 int32) int32

//go:linkname F_vasprintf github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_vasprintf
func F_vasprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__216__throw_bad_castB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__216__throw_bad_castB8ne200100Ev
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module)

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEPKNS_12basic_stringIcS3_NS_9allocatorIcEEEENS_5ctypeIcEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE15__do_get_signedIxEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_
func F__ZNSt3__29__num_getIcE19__stage2_float_prepERNS_8ios_baseEPcRcS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_
func F__ZNSt3__29__num_getIcE19__stage2_float_loopEcRbRcPcRS4_ccRKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPjRSE_RjS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32

//go:linkname F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj
func F__ZNSt3__215__num_get_floatB8ne200100IfEET_PKcS3_Rj(m *base.Module, l0 int32, l1 int32, l2 int32) float32

//go:linkname F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb
func F__ZNSt3__214__scan_keywordB8ne200100INS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEPKNS_12basic_stringIwS3_NS_9allocatorIwEEEENS_5ctypeIwEEEET0_RT_SE_SD_SD_RKT1_Rjb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_
func F__ZNKSt3__27num_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_get_unsignedItEES4_S4_S4_RNS_8ios_baseERjRT_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz
func F__ZNSt3__219__libcpp_snprintf_lEPcmP15__locale_structPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEcT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEcT_PKc
func F__ZNKSt3__27num_putIcNS_19ostreambuf_iteratorIcNS_11char_traitsIcEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEcT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE
func F__ZNSt3__29__num_putIwE21__widen_and_group_intEPcS2_S2_PwRS3_S4_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_
func F__ZNSt3__216__pad_and_outputB8ne200100IwNS_11char_traitsIwEEEENS_19ostreambuf_iteratorIT_T0_EES6_PKS4_S8_S8_RNS_8ios_baseES4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEwT_PKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEwT_PKc
func F__ZNKSt3__27num_putIwNS_19ostreambuf_iteratorIwNS_11char_traitsIwEEEEE17__do_put_integralB8ne200100IyEES4_S4_RNS_8ios_baseEwT_PKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE
func F__ZNSt3__29__num_putIwE23__widen_and_group_floatEPcS2_S2_PwRS3_S4_RKNS_6localeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKcSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi
func F__ZNSt3__220__get_up_to_n_digitsB8ne200100IcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEEEiRT0_S5_RjRKNS_5ctypeIT_EEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIcEE
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE17__get_white_spaceERS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE
func F__ZNKSt3__28time_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE13__get_percentERS4_S4_RjRKNS_5ctypeIcEE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_
func F__ZNKSt3__28time_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE3getES4_S4_RNS_8ios_baseERjP2tmPKwSC_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__214__locale_guardD2B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__214__locale_guardD2B8ne200100Ev
func F__ZNSt3__214__locale_guardD2B8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_
func F__ZNSt3__29money_getIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIcEERNS_10unique_ptrIcPFvPvEEERPcSM_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_
func F__ZNSt3__29money_getIwNS_19istreambuf_iteratorIwNS_11char_traitsIwEEEEE8__do_getERS4_S4_bRKNS_6localeEjRjRbRKNS_5ctypeIwEERNS_10unique_ptrIwPFvPvEEERPwSM_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEE8__appendEm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26locale7classicEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26locale7classicEv
func F__ZNSt3__26locale7classicEv(m *base.Module) int32

//go:linkname F__ZNSt3__217moneypunct_bynameIcLb0EE4initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__217moneypunct_bynameIcLb0EE4initEPKc
func F__ZNSt3__217moneypunct_bynameIcLb0EE4initEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26localeD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26localeD1Ev
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26localeaSERKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26localeaSERKS0_
func F__ZNSt3__26localeaSERKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26locale14__install_ctorERKS0_PNS0_5facetEl github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26locale14__install_ctorERKS0_PNS0_5facetEl
func F__ZNSt3__26locale14__install_ctorERKS0_PNS0_5facetEl(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNSt3__26locale2id5__getEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26locale2id5__getEv
func F__ZNSt3__26locale2id5__getEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNKSt3__26locale9use_facetERNS0_2idE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNKSt3__26locale9use_facetERNS0_2idE
func F__ZNKSt3__26locale9use_facetERNS0_2idE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_
func F__ZNSt3__2plB8ne200100IcNS_11char_traitsIcEENS_9allocatorIcEEEENS_12basic_stringIT_T0_T1_EEPKS6_OS9_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNSt3__215numpunct_bynameIwE6__initEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__215numpunct_bynameIwE6__initEPKc
func F__ZNSt3__215numpunct_bynameIwE6__initEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__210__time_putD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__210__time_putD2Ev
func F__ZNSt3__210__time_putD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE5eraseB8ne200100ENS_11__wrap_iterIPKcEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE5eraseB8ne200100ENS_11__wrap_iterIPKcEE
func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE5eraseB8ne200100ENS_11__wrap_iterIPKcEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def
func F__ZN23Item_func_dyncol_createC2EP3THDR4ListI4ItemEP21st_dyncall_create_def(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE
func F__ZN3fmt3v126detail18parse_format_specsIcEEPKT_S5_S5_RNS1_20dynamic_format_specsIS3_EERNS0_13parse_contextIS3_EENS1_4typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE
func F__ZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsE(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v1212report_errorEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3fmt3v1212report_errorEPKc
func F__ZN3fmt3v1212report_errorEPKc(m *base.Module, l0 int32)

//go:linkname F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_
func F__ZN3fmt3v126detail13copy_noinlineIcPKcNS0_14basic_appenderIcEEEET1_T0_S8_S7_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i
func F__ZN3fmt3v126detail14format_decimalIcyNS0_14basic_appenderIcEETnNSt3__29enable_ifIXntsr3std10is_pointerINS5_9remove_cvINS5_16remove_referenceIT1_E4typeEE4typeEEE5valueEiE4typeELi0EEES9_S9_T0_i(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE1ENS0_14basic_appenderIcEERZNS1_10write_charIcS5_EET0_S7_T_RKNS0_12format_specsEEUlS5_E_EET1_SE_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_
func F__ZN3fmt3v126detail12write_paddedIcLNS0_5alignE2ENS0_14basic_appenderIcEEZNS1_9write_intIS5_ycEET_S7_T0_jRKNS0_12format_specsERKNS1_14digit_groupingIT1_EEEUlS5_E_EESD_SD_SB_mmOT2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_
func F__ZN3fmt3v126detail14write_exponentIcNS0_14basic_appenderIcEEEET0_iS5_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Item_sumC2EP3THDPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Item_sumC2EP3THDPS_
func F__ZN8Item_sumC2EP3THDPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_
func F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root
func F__ZN4ListI4ItemE10push_frontEPKS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL
func F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Item_char_typecast26check_truncation_with_warnEP6Stringm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Item_char_typecast26check_truncation_with_warnEP6Stringm
func F__ZN18Item_char_typecast26check_truncation_with_warnEP6Stringm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN18Item_char_typecast22fix_length_and_dec_strEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Item_char_typecast22fix_length_and_dec_strEv
func F__ZN18Item_char_typecast22fix_length_and_dec_strEv(m *base.Module, l0 int32)

//go:linkname F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String
func F__ZN19Item_func_to_number24convert_to_mb1_if_neededEP6String(m *base.Module, l0 int32) int32

//go:linkname F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st
func F__ZNK6Parser11Approximate13to_dbln_fixedEN9Tokenizer2LSEPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_
func F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN17Item_xml_str_func3XML5parseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17Item_xml_str_func3XML5parseEv
func F__ZN17Item_xml_str_func3XML5parseEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17Item_xml_str_funcD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_xml_str_funcD2Ev
func F__ZN17Item_xml_str_funcD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z14st_append_jsonP6StringPK15charset_info_stPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14st_append_jsonP6StringPK15charset_info_stPKhj
func F__Z14st_append_jsonP6StringPK15charset_info_stPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE
func F__Z20report_json_error_exPKcP16st_json_engine_tS0_iN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi
func F__ZN22Item_func_json_extract9read_jsonEP6StringP16json_value_typesPPcPi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL16copy_value_patchP6StringP16st_json_engine_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16copy_value_patchP6StringP16st_json_engine_t
func F__ZL16copy_value_patchP6StringP16st_json_engine_t(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j
func F__Z13key_tuple_cmpP16st_key_part_infoPKhS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock
func F__Z19mysql_unlock_tablesP3THDP13st_mysql_lock(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21sql_print_informationPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21sql_print_informationPKcz
func F__Z21sql_print_informationPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17sql_print_warningPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_print_warningPKcz
func F__Z17sql_print_warningPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sql_print_errorPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sql_print_errorPKcz
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3THD21binlog_setup_trx_dataEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD21binlog_setup_trx_dataEv
func F__ZN3THD21binlog_setup_trx_dataEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9MYSQL_LOG5closeEj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9MYSQL_LOG5closeEj
func F__ZN9MYSQL_LOG5closeEj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK3THD21binlog_get_cache_mngrEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK3THD21binlog_get_cache_mngrEv
func F__ZNK3THD21binlog_get_cache_mngrEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache
func F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN15Query_log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Query_log_eventD2Ev
func F__ZN15Query_log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN17binlog_cache_data23reset_for_engine_binlogEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17binlog_cache_data23reset_for_engine_binlogEv
func F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m *base.Module, l0 int32)

//go:linkname F__ZN17binlog_cache_data5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17binlog_cache_data5resetEv
func F__ZN17binlog_cache_data5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD21wait_for_prior_commitEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD21wait_for_prior_commitEb
func F__ZN3THD21wait_for_prior_commitEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_eventD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9Log_eventD2Ev
func F__ZN9Log_eventD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD
func F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Event_log15set_write_errorEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN9Event_log15set_write_errorEP3THDb
func F__ZN9Event_log15set_write_errorEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc
func F__ZN9MYSQL_LOG13generate_nameEPKcS1_bPc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb
func F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG13new_file_implEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13MYSQL_BIN_LOG13new_file_implEb
func F__ZN13MYSQL_BIN_LOG13new_file_implEb(m *base.Module, l0 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb
func F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD27binlog_start_trans_and_stmtEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD27binlog_start_trans_and_stmtEv
func F__ZN3THD27binlog_start_trans_and_stmtEv(m *base.Module, l0 int32)

//go:linkname F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb
func F__Z29binlog_get_pending_rows_eventP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24load_global_binlog_stateP21rpl_binlog_state_base github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24load_global_binlog_stateP21rpl_binlog_state_base
func F__Z24load_global_binlog_stateP21rpl_binlog_state_base(m *base.Module)

//go:linkname F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm
func F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m *base.Module, l0 int32)

//go:linkname F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj
func F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13MYSQL_BIN_LOG44write_binlog_checkpoint_event_already_lockedEPKcj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13MYSQL_BIN_LOG44write_binlog_checkpoint_event_already_lockedEPKcj
func F__ZN13MYSQL_BIN_LOG44write_binlog_checkpoint_event_already_lockedEPKcj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE
func F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m *base.Module, l0 int32)

//go:linkname F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b
func F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm
func F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg
func F__ZN28Format_description_log_eventC2EhPKc24enum_binlog_checksum_alg(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event
func F__ZN28Format_description_log_event16start_decryptionEP26Start_encryption_log_event(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Log_event_writer12write_footerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Log_event_writer12write_footerEv
func F__ZN16Log_event_writer12write_footerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9Log_event12write_headerEP16Log_event_writerm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9Log_event12write_headerEP16Log_event_writerm
func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Query_log_eventC2EP3THDPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN15Query_log_eventC2EP3THDPKcmbbbi
func F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj
func F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z18my_decimal2secondsPK10my_decimalPyPmS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18my_decimal2secondsPK10my_decimalPyPmS3_
func F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK10my_decimal11to_longlongEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK10my_decimal11to_longlongEb
func F__ZNK10my_decimal11to_longlongEb(m *base.Module, l0 int32, l1 int32) int64

//go:linkname F_net_end github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_net_end
func F_net_end(m *base.Module, l0 int32)

//go:linkname F_net_real_write github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F_net_real_write
func F_net_real_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_write github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_write
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F_my_net_set_read_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_my_net_set_read_timeout
func F_my_net_set_read_timeout(m *base.Module, l0 int32, l1 int32)

//go:linkname F_my_net_set_write_timeout github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_my_net_set_write_timeout
func F_my_net_set_write_timeout(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM
func F__ZN8SEL_TREEC2EPS_bP15RANGE_OPT_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_
func F__ZL15and_range_treesP15RANGE_OPT_PARAMP8SEL_TREES2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN9Sql_allocnwEm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN9Sql_allocnwEm
func F__ZN9Sql_allocnwEm(m *base.Module, l0 int32) int32

//go:linkname F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi
func F__Z11make_selectP5TABLEyyP4ItemP9SORT_INFObPi(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN10SQL_SELECTD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECTD2Ev
func F__ZN10SQL_SELECTD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string
func F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18Json_writer_object3addEPKcy
func F__ZN18Json_writer_object3addEPKcy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info
func F__ZL12trace_rangesP17Json_writer_arrayP5PARAMjP7SEL_ARGPK16st_key_part_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN18Json_writer_objectC2EP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18Json_writer_objectC2EP3THDPKc
func F__ZN18Json_writer_objectC2EP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Json_writer_object3addEPKcb
func F__ZN18Json_writer_object3addEPKcb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Json_writer_object3addEPKcd github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN18Json_writer_object3addEPKcd
func F__ZN18Json_writer_object3addEPKcd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE
func F__ZN10SQL_SELECT17test_quick_selectEP3THD6BitmapILj64EEyybbbbN9Item_func6BitmapE(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Json_writer_object14add_table_nameEPK5TABLE
func F__ZN18Json_writer_object14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16prune_partitionsP3THDP5TABLEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16prune_partitionsP3THDP5TABLEP4Item
func F__Z16prune_partitionsP3THDP5TABLEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_
func F__ZL7tree_orP15RANGE_OPT_PARAMP8SEL_TREES2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item
func F__ZL20get_mm_leaf_for_LIKEP14Item_bool_funcP15RANGE_OPT_PARAMP5FieldP8KEY_PARTN9Item_func8FunctypeEP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL28update_weight_for_single_argP7SEL_ARG github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL28update_weight_for_single_argP7SEL_ARG
func F__ZL28update_weight_for_single_argP7SEL_ARG(m *base.Module, l0 int32) int32

//go:linkname F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_
func F__ZN4ListI10SEL_IMERGEE9push_backEPKS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item
func F__ZN14Item_bool_func21get_full_func_mm_treeEP15RANGE_OPT_PARAMP10Item_fieldP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK7SEL_ARG16get_max_key_partEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK7SEL_ARG16get_max_key_partEv
func F__ZNK7SEL_ARG16get_max_key_partEv(m *base.Module, l0 int32) int32

//go:linkname F__Z19prune_sel_arg_graphP7SEL_ARGj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z19prune_sel_arg_graphP7SEL_ARGj
func F__Z19prune_sel_arg_graphP7SEL_ARGj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv
func F__ZN18QUICK_RANGE_SELECT13row_in_rangesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN17QUICK_SELECT_DESCC2EP18QUICK_RANGE_SELECTj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17QUICK_SELECT_DESCC2EP18QUICK_RANGE_SELECTj
func F__ZN17QUICK_SELECT_DESCC2EP18QUICK_RANGE_SELECTj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_func_betweenD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Item_func_betweenD2Ev
func F__ZN17Item_func_betweenD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN18Json_writer_object3addIxvEERS_PKcT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18Json_writer_object3addIxvEERS_PKcT_
func F__ZN18Json_writer_object3addIxvEERS_PKcT_(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi
func F__ZNK14Item_bool_func20with_sargable_substrEPP10Item_fieldPi(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z34substitute_indexed_vcols_for_tableP5TABLEP4ItemP8st_orderP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z34substitute_indexed_vcols_for_tableP5TABLEP4ItemP8st_orderP13st_select_lex
func F__Z34substitute_indexed_vcols_for_tableP5TABLEP4ItemP8st_orderP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option
func F__Z26sql_create_definition_filePK25st_mysql_const_lex_stringS1_S1_PhP11File_option(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb
func F__Z17sql_parse_preparePK25st_mysql_const_lex_stringP11st_mem_rootb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook
func F__ZNK11File_parser5parseEPhP11st_mem_rootP11File_optionjP16Unknown_key_hook(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_
func F__ZN8Protocol22wire_net_store_data_csEPKhmPK15charset_info_stS4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18calc_metadata_hashP3THDP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18calc_metadata_hashP3THDP4ListI4ItemE
func F__ZL18calc_metadata_hashP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb
func F__Z16init_read_recordP11READ_RECORDP3THDP5TABLEP10SQL_SELECTP9SORT_INFOibb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z15end_read_recordP11READ_RECORD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15end_read_recordP11READ_RECORD
func F__Z15end_read_recordP11READ_RECORD(m *base.Module, l0 int32)

//go:linkname F__ZN7sys_varC2EP13sys_var_chainPKcS3_ili16get_opt_arg_type20enum_mysql_show_typexP8PolyLockNS_18binlog_status_enumEPFbPS_P3THDP7set_varEPFbS9_SB_13enum_var_typeES3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7sys_varC2EP13sys_var_chainPKcS3_ili16get_opt_arg_type20enum_mysql_show_typexP8PolyLockNS_18binlog_status_enumEPFbPS_P3THDP7set_varEPFbS9_SB_13enum_var_typeES3_
func F__ZN7sys_varC2EP13sys_var_chainPKcS3_ili16get_opt_arg_type20enum_mysql_show_typexP8PolyLockNS_18binlog_status_enumEPFbPS_P3THDP7set_varEPFbS9_SB_13enum_var_typeES3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32

//go:linkname F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh
func F__ZN7sys_var14val_str_nolockEP6StringP3THDPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23mysql_del_sys_var_chainP7sys_var github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23mysql_del_sys_var_chainP7sys_var
func F__Z23mysql_del_sys_var_chainP7sys_var(m *base.Module, l0 int32)

//go:linkname F__ZN15Gis_read_stream13set_error_msgEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15Gis_read_stream13set_error_msgEPKc
func F__ZN15Gis_read_stream13set_error_msgEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15Gis_read_stream17check_next_symbolEc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN15Gis_read_stream17check_next_symbolEc
func F__ZN15Gis_read_stream17check_next_symbolEc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Geometry10find_classEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Geometry10find_classEPKcm
func F__ZN8Geometry10find_classEPKcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver
func F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi
func F__ZN9Gis_point19calculate_haversineEPK8GeometrydPi(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) float64

//go:linkname F__ZN9Gis_point30spherical_distance_multipointsEP8GeometrydPdPi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Gis_point30spherical_distance_multipointsEP8GeometrydPdPi
func F__ZN9Gis_point30spherical_distance_multipointsEP8GeometrydPdPi(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32

//go:linkname F__ZN15Gis_line_string13init_from_wktEP15Gis_read_streamP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN15Gis_line_string13init_from_wktEP15Gis_read_streamP6String
func F__ZN15Gis_line_string13init_from_wktEP15Gis_read_streamP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String
func F__ZN15Gis_line_string13init_from_wkbEPKcjN8Geometry12wkbByteOrderEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z15sp_cache_insertPP8sp_cacheP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15sp_cache_insertPP8sp_cacheP7sp_head
func F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head
func F__ZNK10Sp_handler15db_find_routineEP3THDPK23Database_qualified_namePP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN15start_new_transD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15start_new_transD2Ev
func F__ZN15start_new_transD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head
func F__ZNK10Sp_handler25sp_clone_and_link_routineEP3THDPK23Database_qualified_nameP7sp_head(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST
func F__Z28sp_update_stmt_used_routinesP3THDP17Query_tables_listP8Hash_setI19Sroutine_hash_entryEP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb
func F__ZNK10Sp_handler30sp_load_for_information_schemaEP3THDP5TABLERK25st_mysql_const_lex_stringS6_S6_S6_yPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32

//go:linkname F__ZN3THD20sp_prepare_func_itemEPP4Itemj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD20sp_prepare_func_itemEPP4Itemj
func F__ZN3THD20sp_prepare_func_itemEPP4Itemj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head7destroyEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN7sp_head7destroyEPS_
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32)

//go:linkname F__ZN11sp_pcontextD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11sp_pcontextD2Ev
func F__ZN11sp_pcontextD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type
func F__ZN10sp_package7LexList4findERK25st_mysql_const_lex_string12enum_sp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7sp_head12set_stmt_endEP3THDPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head12set_stmt_endEP3THDPKc
func F__ZN7sp_head12set_stmt_endEP3THDPKc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN7sp_head26is_not_allowed_in_functionEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head26is_not_allowed_in_functionEPKc
func F__ZN7sp_head26is_not_allowed_in_functionEPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label
func F__ZN7sp_head14push_backpatchEP3THDP8sp_instrP8sp_label(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7sp_head9add_instrEP8sp_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7sp_head9add_instrEP8sp_instr
func F__ZN7sp_head9add_instrEP8sp_instr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head9backpatchEP8sp_label github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7sp_head9backpatchEP8sp_label
func F__ZN7sp_head9backpatchEP8sp_label(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta
func F__ZN7sp_head18add_cont_backpatchEP17sp_instr_opt_meta(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_
func F__ZN7sp_head29add_used_tables_to_table_listEP3THDPPP10TABLE_LISTS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN12sp_lex_instrD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12sp_lex_instrD2Ev
func F__ZN12sp_lex_instrD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN11sp_pcontext11pop_contextEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext11pop_contextEv
func F__ZN11sp_pcontext11pop_contextEv(m *base.Module, l0 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_variableEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E
func F__ZN11sp_pcontext10push_labelEP3THDPK25st_mysql_const_lex_stringjN8sp_label9enum_typeEP4ListIS5_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb
func F__ZNK11sp_pcontext13find_type_defERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11sp_rcontext11pop_cursorsEP3THDm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11sp_rcontext11pop_cursorsEP3THDm
func F__ZN11sp_rcontext11pop_cursorsEP3THDm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11sp_rcontext12set_variableEP3THDjPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11sp_rcontext12set_variableEP3THDjPP4Item
func F__ZN11sp_rcontext12set_variableEP3THDjPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item
func F__ZN11sp_rcontext30set_variable_composite_by_nameEP3THDjRK25st_mysql_const_lex_stringPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb
func F__ZN9sp_cursor5fetchEP3THDP4ListI15sp_fetch_targetEb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17wild_case_comparePK15charset_info_stPKcS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17wild_case_comparePK15charset_info_stPKcS3_
func F__Z17wild_case_comparePK15charset_info_stPKcS3_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19close_thread_tablesP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19close_thread_tablesP3THD
func F__Z19close_thread_tablesP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z12unique_tableP3THDP10TABLE_LISTS2_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z12unique_tableP3THDP10TABLE_LISTS2_j
func F__Z12unique_tableP3THDP10TABLE_LISTS2_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE
func F__ZN18Locked_tables_list21mark_table_for_reopenEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb
func F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE
func F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_
func F__Z16make_leaves_listP3THDR4ListI10TABLE_LISTEPS2_bS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZL28store_top_level_join_columnsP3THDP10TABLE_LISTS2_S2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL28store_top_level_join_columnsP3THDP10TABLE_LISTS2_S2_
func F__ZL28store_top_level_join_columnsP3THDP10TABLE_LISTS2_S2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE
func F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb
func F__Z36fill_record_n_invoke_before_triggersP3THDP5TABLER4ListI4ItemES6_b14trg_event_typePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z13setup_ftfuncsP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13setup_ftfuncsP13st_select_lex
func F__Z13setup_ftfuncsP13st_select_lex(m *base.Module, l0 int32) int32

//go:linkname F__Z12init_ftfuncsP3THDP13st_select_lexb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z12init_ftfuncsP3THDP13st_select_lexb
func F__Z12init_ftfuncsP3THDP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27open_system_tables_for_readP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27open_system_tables_for_readP3THDP10TABLE_LIST
func F__Z27open_system_tables_for_readP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup
func F__Z14open_log_tableP3THDP10TABLE_LISTP18Open_tables_backup(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15close_log_tableP3THDP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15close_log_tableP3THDP18Open_tables_backup
func F__Z15close_log_tableP3THDP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE
func F__ZN11Query_cache8try_lockEP3THDNS_19Cache_try_lock_modeE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Query_cache10free_cacheEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_cache10free_cacheEv
func F__ZN11Query_cache10free_cacheEv(m *base.Module)

//go:linkname F__ZN11Query_cache19free_query_internalEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11Query_cache19free_query_internalEP17Query_cache_block
func F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache17write_result_dataEPP17Query_cache_blockmPhS1_NS0_10block_typeE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache17write_result_dataEPP17Query_cache_blockmPhS1_NS0_10block_typeE
func F__ZN11Query_cache17write_result_dataEPP17Query_cache_blockmPhS1_NS0_10block_typeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN11Query_cache5abortEP3THDP15Query_cache_tls github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Query_cache5abortEP3THDP15Query_cache_tls
func F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block
func F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc
func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex
func F__ZN24Item_singlerow_subselectC2EP3THDP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17Item_in_subselect14get_identifierEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Item_in_subselect14get_identifierEv
func F__ZN17Item_in_subselect14get_identifierEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result
func F__ZN4JOINC2EP3THDR4ListI4ItemEyP13select_result(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32

//go:linkname F__ZN31subselect_uniquesubquery_engine10scan_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN31subselect_uniquesubquery_engine10scan_tableEv
func F__ZN31subselect_uniquesubquery_engine10scan_tableEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN9store_key4copyEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9store_key4copyEP3THD
func F__ZN9store_key4copyEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy
func F__ZNK11Ordered_key20cmp_keys_by_row_dataEyy(m *base.Module, l0 int32, l1 int64, l2 int64) int32

//go:linkname F__ZN28subselect_rowid_merge_engineD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN28subselect_rowid_merge_engineD2Ev
func F__ZN28subselect_rowid_merge_engineD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNK13Key_part_spec18check_key_for_blobEPK7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK13Key_part_spec18check_key_for_blobEPK7handler
func F__ZNK13Key_part_spec18check_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Key_part_spec26init_multiple_key_for_blobEPK7handler github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Key_part_spec26init_multiple_key_for_blobEPK7handler
func F__ZN13Key_part_spec26init_multiple_key_for_blobEPK7handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11Foreign_key8validateER4ListI12Create_fieldE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Foreign_key8validateER4ListI12Create_fieldE
func F__ZN11Foreign_key8validateER4ListI12Create_fieldE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD14awake_no_mutexE12killed_stateiPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD14awake_no_mutexE12killed_stateiPKc
func F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9StatementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9StatementD2Ev
func F__ZN9StatementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_thd_alloc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_alloc
func F_thd_alloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_calloc github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F_thd_calloc
func F_thd_calloc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX
func F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12reset_killedEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD12reset_killedEv
func F__ZN3THD12reset_killedEv(m *base.Module, l0 int32)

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

//go:linkname F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm
func F__ZNK3THD30reinterpret_string_from_binaryEP25st_mysql_const_lex_stringPK15charset_info_stPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm
func F__ZNK3THD18convert_with_errorEPK15charset_info_stP19st_mysql_lex_stringS2_PKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root
func F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity
func F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN11Query_arena15set_query_arenaEPS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Query_arena15set_query_arenaEPS_
func F__ZN11Query_arena15set_query_arenaEPS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb
func F__ZN11Query_arena33to_ident_db_opt_casedn_with_errorERK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN9Statement22set_n_backup_statementEPS_S0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN9Statement22set_n_backup_statementEPS_S0_
func F__ZN9Statement22set_n_backup_statementEPS_S0_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN9Statement16push_active_stmtE15active_dml_stmt github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9Statement16push_active_stmtE15active_dml_stmt
func F__ZN9Statement16push_active_stmtE15active_dml_stmt(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext
func F__ZNK9my_var_sp12get_rcontextEP11sp_rcontext(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12get_variableERK16sp_rcontext_addr github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3THD12get_variableERK16sp_rcontext_addr
func F__ZN3THD12get_variableERK16sp_rcontext_addr(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK16Security_context17priv_user_matchesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK16Security_context17priv_user_matchesEPKS_
func F__ZNK16Security_context17priv_user_matchesEPKS_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_
func F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup
func F__ZN3THD32restore_backup_open_tables_stateEP18Open_tables_backup(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22destroy_background_thdP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z22destroy_background_thdP3THD
func F__Z22destroy_background_thdP3THD(m *base.Module, l0 int32)

//go:linkname F_thd_wait_begin github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_thd_wait_begin
func F_thd_wait_begin(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN15start_new_trans23restore_old_transactionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN15start_new_trans23restore_old_transactionEv
func F__ZN15start_new_trans23restore_old_transactionEv(m *base.Module, l0 int32)

//go:linkname F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh
func F__ZN3THD16binlog_write_rowEP5TABLEP9Event_logP17binlog_cache_databPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN3THD31binlog_flush_pending_rows_eventEbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD31binlog_flush_pending_rows_eventEbb
func F__ZN3THD31binlog_flush_pending_rows_eventEbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD19binlog_for_noop_dmlEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN3THD19binlog_for_noop_dmlEb
func F__ZN3THD19binlog_for_noop_dmlEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi
func F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb
func F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN15wait_for_commit18prior_commit_errorEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN15wait_for_commit18prior_commit_errorEP3THD
func F__ZN15wait_for_commit18prior_commit_errorEP3THD(m *base.Module, l0 int32)

//go:linkname F__ZN3THD20collect_unit_resultsEyy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD20collect_unit_resultsEyy
func F__ZN3THD20collect_unit_resultsEyy(m *base.Module, l0 int32, l1 int64, l2 int64)

//go:linkname F__ZN3THD29report_collected_unit_resultsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3THD29report_collected_unit_resultsEv
func F__ZN3THD29report_collected_unit_resultsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t
func F__ZN3THD17timestamp_to_TIMEEP13st_mysql_timelm11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z11load_db_optP3THDPKcP23Schema_specification_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11load_db_optP3THDPKcP23Schema_specification_st
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb
func F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root
func F__ZN11Delete_plan24save_explain_delete_dataEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb
func F__ZN11Update_plan24save_explain_data_internEP3THDP11st_mem_rootP14Explain_updateb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5TABLE10delete_rowILb0EEEib github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5TABLE10delete_rowILb0EEEib
func F__ZN5TABLE10delete_rowILb0EEEib(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_refpos_order_cmp github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F_refpos_order_cmp
func F_refpos_order_cmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL24record_should_be_deletedP3THDP5TABLEP10SQL_SELECTP14Explain_deleteb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24record_should_be_deletedP3THDP5TABLEP10SQL_SELECTP14Explain_deleteb
func F__ZL24record_should_be_deletedP3THDP5TABLEP10SQL_SELECTP14Explain_deleteb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN7handler19ha_index_or_rnd_endEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7handler19ha_index_or_rnd_endEv
func F__ZN7handler19ha_index_or_rnd_endEv(m *base.Module, l0 int32) int32

//go:linkname F__Z20mysql_handle_derivedP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20mysql_handle_derivedP3LEXj
func F__Z20mysql_handle_derivedP3LEXj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Sql_condition19copy_opt_attributesEPKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Sql_condition19copy_opt_attributesEPKS_
func F__ZN13Sql_condition19copy_opt_attributesEPKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Diagnostics_areaC2Eybb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Diagnostics_areaC2Eybb
func F__ZN16Diagnostics_areaC2Eybb(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname F__ZN16Diagnostics_area13set_ok_statusEyyPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN16Diagnostics_area13set_ok_statusEyyPKc
func F__ZN16Diagnostics_area13set_ok_statusEyyPKc(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32)

//go:linkname F__ZN12Warning_info5clearEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12Warning_info5clearEy
func F__ZN12Warning_info5clearEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm
func F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc
func F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz
func F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z8err_convPcjPKcjPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z8err_convPcjPKcjPK15charset_info_st
func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23vers_insert_history_rowP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23vers_insert_history_rowP5TABLE
func F__Z23vers_insert_history_rowP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX5startEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX5startEP3THD
func F__ZN3LEX5startEP3THD(m *base.Module, l0 int32, l1 int32)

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

//go:linkname F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string
func F__Z18is_native_functionP3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident
func F__ZN13st_select_lex17mark_as_dependentEP3THDPS_P10Item_ident(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13st_select_lex16add_item_to_listEP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16add_item_to_listEP3THDP4Item
func F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18st_select_lex_unit5printEP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit5printEP6String15enum_query_type
func F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string
func F__ZN3LEX10copy_db_toEP25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN18st_select_lex_unit9set_limitEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN18st_select_lex_unit9set_limitEP13st_select_lex
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex31optimize_unflattened_subqueriesEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex31optimize_unflattened_subqueriesEb
func F__ZN13st_select_lex31optimize_unflattened_subqueriesEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13st_select_lex16set_explain_typeEb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN13st_select_lex16set_explain_typeEb
func F__ZN13st_select_lex16set_explain_typeEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN13st_select_lex14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13st_select_lex14handle_derivedEP3LEXj
func F__ZN13st_select_lex14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13st_select_lex16save_leaf_tablesEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16save_leaf_tablesEP3THD
func F__ZN13st_select_lex16save_leaf_tablesEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3LEX10alloc_unitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN3LEX10alloc_unitEv
func F__ZN3LEX10alloc_unitEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit
func F__ZN3LEX22wrap_unit_into_derivedEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler
func F__ZNK3LEX13find_variableEPK25st_mysql_const_lex_stringPP11sp_pcontextPPK19Sp_rcontext_handler(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX36sp_variable_declarations_set_defaultEP3THDiP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string
func F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string
func F__ZN16Lex_ident_sys_st8copy_sysEPK3THDPK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex
func F__ZN20Lex_order_limit_lock6set_toEP13st_select_lex(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb
func F__ZN3LEX24parsed_select_expr_startEP13st_select_lexS1_15sub_select_typeb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE
func F__Z28get_corresponding_field_pairP4ItemR4ListI10Field_pairE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z9free_listP6I_ListI8i_stringE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z9free_listP6I_ListI8i_stringE
func F__Z9free_listP6I_ListI8i_stringE(m *base.Module, l0 int32)

//go:linkname F__ZN9base_list4copyEPKS_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9base_list4copyEPKS_P11st_mem_root
func F__ZN9base_list4copyEPKS_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN21Sql_cmd_analyze_table7executeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21Sql_cmd_analyze_table7executeEP3THD
func F__ZN21Sql_cmd_analyze_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20Sql_cmd_repair_table7executeEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20Sql_cmd_repair_table7executeEP3THD
func F__ZN20Sql_cmd_repair_table7executeEP3THD(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__Z22partition_key_modifiedP5TABLEPK9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z22partition_key_modifiedP5TABLEPK9st_bitmap
func F__Z22partition_key_modifiedP5TABLEPK9st_bitmap(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj
func F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL24get_sub_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL24get_sub_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj
func F__ZL24get_sub_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list
func F__Z24make_used_partitions_strP11st_mem_rootP14partition_infoP6StringR11String_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21create_partition_namePcmPKcS1_jb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21create_partition_namePcmPKcS1_jb
func F__Z21create_partition_namePcmPKcS1_jb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j
func F__Z24create_subpartition_namePcmPKcRK19Lex_ident_partitionS4_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZL16get_part_id_hashjP4ItemPjPx github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL16get_part_id_hashjP4ItemPjPx
func F__ZL16get_part_id_hashjP4ItemPjPx(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_logger_write github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F_logger_write
func F_logger_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi
func F__ZL20plugin_find_internalPK25st_mysql_const_lex_stringi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11plugin_lockP3THDP13st_plugin_int github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11plugin_lockP3THDP13st_plugin_int
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18plugin_unlock_listP3THDPP13st_plugin_intm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z18plugin_unlock_listP3THDPP13st_plugin_intm
func F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_
func F__Z24plugin_foreach_with_maskP3THDPFcS0_P13st_plugin_intPvEijS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z30sync_dynamic_session_variablesP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z30sync_dynamic_session_variablesP3THDb
func F__Z30sync_dynamic_session_variablesP3THDb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN18Prepared_statementC2EP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18Prepared_statementC2EP3THD
func F__ZN18Prepared_statementC2EP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN9StatementC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9StatementC2Ev
func F__ZN9StatementC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZL19execute_server_codeP3THDPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL19execute_server_codeP3THDPKcm
func F__ZL19execute_server_codeP3THDPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18Prepared_statementD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18Prepared_statementD2Ev
func F__ZN18Prepared_statementD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Ed_connectionD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Ed_connectionD2Ev
func F__ZN13Ed_connectionD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN13st_join_table12preread_initEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table12preread_initEv
func F__ZN13st_join_table12preread_initEv(m *base.Module, l0 int32) int32

//go:linkname F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex
func F__Z12mysql_selectP3THDP10TABLE_LISTR4ListI4ItemEPS4_jP8st_orderS9_S7_S9_yP13select_resultP18st_select_lex_unitP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32) int32

//go:linkname F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit
func F__ZN4JOIN7prepareEP10TABLE_LISTP4ItemjP8st_orderbS5_S3_S5_P13st_select_lexP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST
func F__ZN13st_select_lex16vers_setup_condsEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b
func F__ZN4JOIN18make_sum_func_listER4ListI4ItemES3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE
func F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_
func F__Z25const_expression_in_whereP4ItemS0_P5FieldPS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal
func F__Z20eliminate_item_equalP3THDP4ItemP10COND_EQUALP10Item_equal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN18Json_writer_object14add_table_nameEPK13st_join_table github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18Json_writer_object14add_table_nameEPK13st_join_table
func F__ZN18Json_writer_object14add_table_nameEPK13st_join_table(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj
func F__ZL20test_if_order_by_keyP4JOINP8st_orderP5TABLEjPj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order
func F__ZN4JOIN20add_sorting_to_tableEP13st_join_tableP8st_order(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb
func F__ZN4JOIN23prepare_sum_aggregatorsEP3THDPP8Item_sumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb
func F__Z16create_tmp_tableP3THDP15TMP_TABLE_PARAMR4ListI4ItemEP8st_orderbbyyPK25st_mysql_const_lex_stringbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32

//go:linkname F__Z14free_tmp_tableP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14free_tmp_tableP3THDP5TABLE
func F__Z14free_tmp_tableP3THDP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN7AGGR_OP8end_sendEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN7AGGR_OP8end_sendEv
func F__ZN7AGGR_OP8end_sendEv(m *base.Module, l0 int32) int32

//go:linkname F__Z12report_errorP5TABLEi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z12report_errorP5TABLEi
func F__Z12report_errorP5TABLEi(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21save_agg_explain_dataP4JOINP14Explain_select github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21save_agg_explain_dataP4JOINP14Explain_select
func F__Z21save_agg_explain_dataP4JOINP14Explain_select(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN4JOIN4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4JOIN4execEv
func F__ZN4JOIN4execEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN4JOIN9join_freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN4JOIN9join_freeEv
func F__ZN4JOIN9join_freeEv(m *base.Module, l0 int32)

//go:linkname F__Z11copy_fieldsP15TMP_TABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z11copy_fieldsP15TMP_TABLE_PARAM
func F__Z11copy_fieldsP15TMP_TABLE_PARAM(m *base.Module, l0 int32)

//go:linkname F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj
func F__ZL20add_key_equal_fieldsP4JOINPP9KEY_FIELDjP14Item_bool_funcP4ItembPS7_jyPP14SARGABLE_PARAMj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32)

//go:linkname F__Z17count_cond_for_njP13st_select_lexP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17count_cond_for_njP13st_select_lexP10TABLE_LIST
func F__Z17count_cond_for_njP13st_select_lexP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_
func F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32)

//go:linkname F__ZL19cost_for_index_readPK3THDPK5TABLEjyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19cost_for_index_readPK3THDPK5TABLEjyb
func F__ZL19cost_for_index_readPK3THDPK5TABLEjyb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)

//go:linkname F__ZN13st_join_table22calc_used_field_lengthEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13st_join_table22calc_used_field_lengthEb
func F__ZN13st_join_table22calc_used_field_lengthEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd
func F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) float64

//go:linkname F__ZL13greedy_searchP4JOINyjj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL13greedy_searchP4JOINyjj
func F__ZL13greedy_searchP4JOINyjj(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__Z33join_limit_shortcut_finalize_planP4JOINPd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z33join_limit_shortcut_finalize_planP4JOINPd
func F__Z33join_limit_shortcut_finalize_planP4JOINPd(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10TABLE_LIST13is_active_sjmEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST13is_active_sjmEv
func F__ZN10TABLE_LIST13is_active_sjmEv(m *base.Module, l0 int32) int32

//go:linkname F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb
func F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y
func F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14open_tmp_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z14open_tmp_tableP5TABLE
func F__Z14open_tmp_tableP5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__Z19simple_remove_constP8st_orderP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19simple_remove_constP8st_orderP4Item
func F__Z19simple_remove_constP8st_orderP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL
func F__Z21check_simple_equalityP3THDRKN12Value_source7ContextEP4ItemS6_P10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb
func F__Z24propagate_new_equalitiesP3THDP4ItemP4ListI10Item_equalEP10COND_EQUALPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj
func F__Z30setup_tmp_table_column_bitmapsP5TABLEPhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_
func F__ZNK17Virtual_tmp_table30sp_find_field_by_name_or_errorEPjRK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21test_if_group_changedR4ListI11Cached_itemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21test_if_group_changedR4ListI11Cached_itemE
func F__Z21test_if_group_changedR4ListI11Cached_itemE(m *base.Module, l0 int32) int32

//go:linkname F__Z20free_underlaid_joinsP3THDP13st_select_lex github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20free_underlaid_joinsP3THDP13st_select_lex
func F__Z20free_underlaid_joinsP3THDP13st_select_lex(m *base.Module, l0 int32)

//go:linkname F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_
func F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String
func F__Z23explain_append_mrr_infoP18QUICK_RANGE_SELECTP6String(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10TABLE_LIST5printEP3THDyP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST5printEP3THDyP6String15enum_query_type
func F__ZN10TABLE_LIST5printEP3THDyP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32)

//go:linkname F__ZN13st_select_lex5printEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN13st_select_lex5printEP3THDP6String15enum_query_type
func F__ZN13st_select_lex5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL11add_ft_keysP16st_dynamic_arrayP13st_join_tableP4Itemy github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL11add_ft_keysP16st_dynamic_arrayP13st_join_tableP4Itemy
func F__ZL11add_ft_keysP16st_dynamic_arrayP13st_join_tableP4Itemy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZL21add_key_fields_for_njP4JOINP10TABLE_LISTPP9KEY_FIELDPjPP14SARGABLE_PARAM github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21add_key_fields_for_njP4JOINP10TABLE_LISTPP9KEY_FIELDPjPP14SARGABLE_PARAM
func F__ZL21add_key_fields_for_njP4JOINP10TABLE_LISTPP9KEY_FIELDPjPP14SARGABLE_PARAM(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z19get_index_for_orderP8st_orderP5TABLEP10SQL_SELECTyPyPbS6_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19get_index_for_orderP8st_orderP5TABLEP10SQL_SELECTyPyPbS6_
func F__Z19get_index_for_orderP8st_orderP5TABLEP10SQL_SELECTyPyPbS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN11Sql_cmd_dml13execute_innerEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Sql_cmd_dml13execute_innerEP3THD
func F__ZN11Sql_cmd_dml13execute_innerEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14select_handler7executeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN14select_handler7executeEv
func F__ZN14select_handler7executeEv(m *base.Module, l0 int32) int32

//go:linkname F__Z25schema_table_store_recordP3THDP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25schema_table_store_recordP3THDP5TABLE
func F__Z25schema_table_store_recordP3THDP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17append_identifierP3THDP6StringPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17append_identifierP3THDP6StringPKcm
func F__Z17append_identifierP3THDP6StringPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name
func F__Z17show_create_tableP3THDP10TABLE_LISTP6StringP22Table_specification_st17enum_with_db_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb
func F__Z28append_identifier_opt_casednP3THDP6StringRK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST
func F__Z25make_cond_for_info_schemaP3THDP4ItemP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j
func F__ZL19store_variable_typeP3THDRK16Spvar_definitionRK16Lex_ident_columnP5TABLEP11TABLE_SHAREPK15charset_info_stS8_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z14fill_variablesP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z14fill_variablesP3THDP10TABLE_LISTP4Item
func F__Z14fill_variablesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z11fill_statusP3THDP10TABLE_LISTP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11fill_statusP3THDP10TABLE_LISTP4Item
func F__Z11fill_statusP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state
func F__Z24get_schema_tables_resultP4JOIN23enum_schema_table_state(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F_thd_get_error_context_description github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_thd_get_error_context_description
func F_thd_get_error_context_description(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_mysql_errno_to_sqlstate github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_mysql_errno_to_sqlstate
func F_mysql_errno_to_sqlstate(m *base.Module, l0 int32) int32

//go:linkname F__ZL16open_stat_tablesP3THDP10TABLE_LISTb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16open_stat_tablesP3THDP10TABLE_LISTb
func F__ZL16open_stat_tablesP3THDP10TABLE_LISTb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST
func F__Z36read_statistics_for_tables_if_neededP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Stat_table_write_iter4initEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN21Stat_table_write_iter4initEj
func F__ZN21Stat_table_write_iter4initEj(m *base.Module, l0 int32) int32

//go:linkname F__ZN13Binary_string10real_allocEm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string10real_allocEm
func F__ZN13Binary_string10real_allocEm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13Binary_string11realloc_rawEm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13Binary_string11realloc_rawEm
func F__ZN13Binary_string11realloc_rawEm(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj
func F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st
func F__ZN6String19set_or_copy_alignedEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN6String9set_asciiEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String9set_asciiEPKcm
func F__ZN6String9set_asciiEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN6String6appendEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6String6appendEPKcm
func F__ZN6String6appendEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string15append_longlongEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN13Binary_string15append_longlongEx
func F__ZN13Binary_string15append_longlongEx(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZN6String6appendEPKcmPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN6String6appendEPKcmPK15charset_info_st
func F__ZN6String6appendEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN13Binary_string7reserveEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Binary_string7reserveEmm
func F__ZN13Binary_string7reserveEmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13Binary_string9qs_appendEd github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13Binary_string9qs_appendEd
func F__ZN13Binary_string9qs_appendEd(m *base.Module, l0 int32, l1 float64)

//go:linkname F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st
func F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root
func F__ZN17Column_definition23sp_prepare_create_fieldEP3THDP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_
func F__ZNK9Lex_identI16Compare_ident_ciE10streq_safeERKS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20rename_field_in_listP12Create_fieldP4ListIKcE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL20rename_field_in_listP12Create_fieldP4ListIKcE
func F__ZL20rename_field_in_listP12Create_fieldP4ListIKcE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL18append_drop_columnP3THDP6StringP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL18append_drop_columnP3THDP6StringP5Field
func F__ZL18append_drop_columnP3THDP6StringP5Field(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10Alter_info19add_stat_drop_indexEP6st_keybP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10Alter_info19add_stat_drop_indexEP6st_keybP11st_mem_root
func F__ZN10Alter_info19add_stat_drop_indexEP6st_keybP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z34mysql_trans_commit_alter_copy_dataP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z34mysql_trans_commit_alter_copy_dataP3THD
func F__Z34mysql_trans_commit_alter_copy_dataP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry
func F__Z19ddl_log_write_entryP16st_ddl_log_entryPP23st_ddl_log_memory_entry(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23ddl_log_increment_phasej github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z23ddl_log_increment_phasej
func F__Z23ddl_log_increment_phasej(m *base.Module, l0 int32) int32

//go:linkname F__Z12ddl_log_syncv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z12ddl_log_syncv
func F__Z12ddl_log_syncv(m *base.Module)

//go:linkname F__ZN19Table_triggers_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN19Table_triggers_listD2Ev
func F__ZN19Table_triggers_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_
func F__ZN19Table_triggers_list16for_all_triggersEM7TriggerFbPvES1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger
func F__ZN19Table_triggers_list11add_triggerEh20trg_action_time_type18trigger_order_typeRK17Lex_ident_triggerP7Trigger(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE
func F__ZN19Table_triggers_list16process_triggersEP3THD14trg_event_type20trg_action_time_typebPbP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty
func F__ZN18st_select_lex_unit7prepareEP10TABLE_LISTP13select_resulty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZN18st_select_lex_unit7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN18st_select_lex_unit7cleanupEv
func F__ZN18st_select_lex_unit7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN13st_select_lex7cleanupEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13st_select_lex7cleanupEv
func F__ZN13st_select_lex7cleanupEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit4execEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN18st_select_lex_unit4execEv
func F__ZN18st_select_lex_unit4execEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN18st_select_lex_unit18set_unique_excludeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN18st_select_lex_unit18set_unique_excludeEv
func F__ZN18st_select_lex_unit18set_unique_excludeEv(m *base.Module, l0 int32)

//go:linkname F__Z14compare_recordPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14compare_recordPK5TABLE
func F__Z14compare_recordPK5TABLE(m *base.Module, l0 int32) int32

//go:linkname F__ZL32prepare_record_for_error_messageiP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL32prepare_record_for_error_messageiP5TABLE
func F__ZL32prepare_record_for_error_messageiP5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21Gcalc_result_receiver9add_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN21Gcalc_result_receiver9add_pointEdd
func F__ZN21Gcalc_result_receiver9add_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN21Gcalc_result_receiver14complete_shapeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Gcalc_result_receiver14complete_shapeEv
func F__ZN21Gcalc_result_receiver14complete_shapeEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Gcalc_result_receiver12single_pointEdd github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Gcalc_result_receiver12single_pointEdd
func F__ZN21Gcalc_result_receiver12single_pointEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32

//go:linkname F__ZN14Gcalc_dyn_listC2Emm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Gcalc_dyn_listC2Emm
func F__ZN14Gcalc_dyn_listC2Emm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14Gcalc_dyn_list13alloc_new_blkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14Gcalc_dyn_list13alloc_new_blkEv
func F__ZN14Gcalc_dyn_list13alloc_new_blkEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN14Gcalc_dyn_listD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14Gcalc_dyn_listD2Ev
func F__ZN14Gcalc_dyn_listD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z15gcalc_sub_coordPjiPKjS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15gcalc_sub_coordPjiPKjS1_
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z10check_wordPK15charset_info_stP10st_typelibPKcS5_PS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10check_wordPK15charset_info_stP10st_typelibPKcS5_PS5_
func F__Z10check_wordPK15charset_info_stP10st_typelibPKcS5_PS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc
func F__Z13set_to_stringP3THDP25st_mysql_const_lex_stringyPPKc(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b
func F__Z20init_tmp_table_shareP3THDP11TABLE_SHAREPKcjS4_S4_b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN11TABLE_SHARE7destroyEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11TABLE_SHARE7destroyEv
func F__ZN11TABLE_SHARE7destroyEv(m *base.Module, l0 int32)

//go:linkname F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh
func F__ZN28Column_definition_attributes28frm_unpack_temporal_with_decEP11TABLE_SHAREjPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z8closefrmP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8closefrmP5TABLE
func F__Z8closefrmP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string
func F__ZN12Lex_ident_db10check_nameERK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE4initEP3THDP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE4initEP3THDP10TABLE_LIST
func F__ZN5TABLE4initEP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST16setup_underlyingEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST16setup_underlyingEP3THD
func F__ZN10TABLE_LIST16setup_underlyingEP3THD(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10TABLE_LIST17prep_check_optionEP3THDh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17prep_check_optionEP3THDh
func F__ZN10TABLE_LIST17prep_check_optionEP3THDh(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10TABLE_LIST17view_check_optionEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10TABLE_LIST17view_check_optionEP3THDb
func F__ZN10TABLE_LIST17view_check_optionEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE20prepare_for_positionEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5TABLE20prepare_for_positionEv
func F__ZN5TABLE20prepare_for_positionEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap
func F__ZN5TABLE19prepare_for_keyreadEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE18mark_index_columnsEjP9st_bitmap github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE18mark_index_columnsEjP9st_bitmap
func F__ZN5TABLE18mark_index_columnsEjP9st_bitmap(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5TABLE30mark_columns_needed_for_deleteEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE30mark_columns_needed_for_deleteEv
func F__ZN5TABLE30mark_columns_needed_for_deleteEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE33mark_columns_per_binlog_row_imageEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE33mark_columns_per_binlog_row_imageEv
func F__ZN5TABLE33mark_columns_per_binlog_row_imageEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE30mark_columns_needed_for_updateEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE30mark_columns_needed_for_updateEv
func F__ZN5TABLE30mark_columns_needed_for_updateEv(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_
func F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN10TABLE_LIST17reinit_before_useEP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10TABLE_LIST17reinit_before_useEP3THD
func F__ZN10TABLE_LIST17reinit_before_useEP3THD(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10TABLE_LIST19process_index_hintsEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10TABLE_LIST19process_index_hintsEP5TABLE
func F__ZN10TABLE_LIST19process_index_hintsEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17init_mdl_requestsP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z17init_mdl_requestsP10TABLE_LIST
func F__Z17init_mdl_requestsP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode
func F__ZN5TABLE21update_virtual_fieldsEP7handler21enum_vcol_update_mode(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE20update_virtual_fieldEP5Fieldb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5TABLE20update_virtual_fieldEP5Fieldb
func F__ZN5TABLE20update_virtual_fieldEP5Fieldb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE24vers_update_fields_vcolsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5TABLE24vers_update_fields_vcolsEv
func F__ZN5TABLE24vers_update_fields_vcolsEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE18period_make_insertEP4ItemP5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE18period_make_insertEP4ItemP5Field
func F__ZN5TABLE18period_make_insertEP4ItemP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5TABLE22insert_portion_of_timeEP3THDRK19vers_select_conds_tPy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE22insert_portion_of_timeEP3THDRK19vers_select_conds_tPy
func F__ZN5TABLE22insert_portion_of_timeEP3THDRK19vers_select_conds_tPy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv
func F__ZN5TABLE41prepare_triggers_for_delete_stmt_or_eventEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5TABLE41prepare_triggers_for_update_stmt_or_eventEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5TABLE41prepare_triggers_for_update_stmt_or_eventEv
func F__ZN5TABLE41prepare_triggers_for_update_stmt_or_eventEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN10TABLE_LIST17reset_const_tableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10TABLE_LIST17reset_const_tableEv
func F__ZN10TABLE_LIST17reset_const_tableEv(m *base.Module, l0 int32)

//go:linkname F__ZN10TABLE_LIST14handle_derivedEP3LEXj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10TABLE_LIST14handle_derivedEP3LEXj
func F__ZN10TABLE_LIST14handle_derivedEP3LEXj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type
func F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_
func F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal31str_to_datetime_or_date_or_timeEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t
func F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc
func F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb
func F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_
func F__Z16time_to_datetimeP3THDPK13st_mysql_timePS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t
func F__Z26time_to_datetime_with_warnP3THDPK13st_mysql_timePS1_16date_conv_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18tz_init_table_listP10TABLE_LIST github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18tz_init_table_listP10TABLE_LIST
func F__ZL18tz_init_table_listP10TABLE_LIST(m *base.Module, l0 int32)

//go:linkname F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj
func F__ZN6UniqueC2EPFiPvPKvS2_ES0_jmj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN6UniqueD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN6UniqueD2Ev
func F__ZN6UniqueD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique5flushEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN6Unique5flushEv
func F__ZN6Unique5flushEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN6Unique5resetEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6Unique5resetEv
func F__ZN6Unique5resetEv(m *base.Module, l0 int32)

//go:linkname F__ZN6Unique3getEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN6Unique3getEP5TABLE
func F__ZN6Unique3getEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE
func F__ZN14partition_info21set_partition_bitmapsEP4ListI6StringE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z23thd_init_client_charsetP3THDj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z23thd_init_client_charsetP3THDj
func F__Z23thd_init_client_charsetP3THDj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Sys_var_enumC2EPKcS1_ilm8CMD_LINEPS1_jP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12Sys_var_enumC2EPKcS1_ilm8CMD_LINEPS1_jP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_
func F__ZN12Sys_var_enumC2EPKcS1_ilm8CMD_LINEPS1_jP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)

//go:linkname F__ZL13check_charsetP7sys_varP3THDP7set_var github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13check_charsetP7sys_varP3THDP7set_var
func F__ZL13check_charsetP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN15Sys_var_flagsetC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15Sys_var_flagsetC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi
func F__ZN15Sys_var_flagsetC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32)

//go:linkname F__ZN11Sys_var_setC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Sys_var_setC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi
func F__ZN11Sys_var_setC2EPKcS1_ilm8CMD_LINEPS1_yP8PolyLockN7sys_var18binlog_status_enumEPFbPS6_P3THDP7set_varEPFbS8_SA_13enum_var_typeES1_Pi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32, l9 int32, l10 int32)

//go:linkname F__ZN12Sys_var_haveC2EPKcS1_ilm8CMD_LINEP8PolyLockN7sys_var18binlog_status_enumEPFbPS5_P3THDP7set_varEPFbS7_S9_13enum_var_typeES1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12Sys_var_haveC2EPKcS1_ilm8CMD_LINEP8PolyLockN7sys_var18binlog_status_enumEPFbPS5_P3THDP7set_varEPFbS7_S9_13enum_var_typeES1_
func F__ZN12Sys_var_haveC2EPKcS1_ilm8CMD_LINEP8PolyLockN7sys_var18binlog_status_enumEPFbPS5_P3THDP7set_varEPFbS7_S9_13enum_var_typeES1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F_rewind github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_rewind
func F_rewind(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIcNS_11char_traitsIcEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE6sentryD1Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE25__put_num_integer_promoteB8ne200100ItEERS3_T_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_
func F__ZNSt3__213basic_ostreamIcNS_11char_traitsIcEEE9__put_numB8ne200100IxEERS3_T_(m *base.Module, l0 int32, l1 int64) int32

//go:linkname F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEED2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEED2Ev
func F__ZNSt3__215basic_streambufIwNS_11char_traitsIwEEED2Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b
func F__ZNSt3__213basic_istreamIwNS_11char_traitsIwEEE6sentryC2ERS3_b(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_
func F__ZNSt3__213basic_ostreamIwNS_11char_traitsIwEEE6sentryC1ERS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE15__init_buf_ptrsB8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE15__init_buf_ptrsB8ne200100Ev
func F__ZNSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE15__init_buf_ptrsB8ne200100Ev(m *base.Module, l0 int32)

//go:linkname F__Z18ut_print_timestampP8_IO_FILE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z18ut_print_timestampP8_IO_FILE
func F__Z18ut_print_timestampP8_IO_FILE(m *base.Module, l0 int32)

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

//go:linkname F__Z23ut_dbg_assertion_failedPKcS0_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23ut_dbg_assertion_failedPKcS0_j
func F__Z23ut_dbg_assertion_failedPKcS0_j(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z10rbt_createmPFiPKvS0_E github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z10rbt_createmPFiPKvS0_E
func F__Z10rbt_createmPFiPKvS0_E(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z12rbt_add_nodeP8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t
func F__ZL29rbt_remove_node_and_rebalanceP8ib_rbt_tP13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv
func F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5tpool10task_groupC2Ejb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5tpool10task_groupC2Ejb
func F__ZN5tpool10task_groupC2Ejb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5tpool10task_groupD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5tpool10task_groupD2Ev
func F__ZN5tpool10task_groupD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z16ib_vector_createP10ib_alloc_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16ib_vector_createP10ib_alloc_tmm
func F__Z16ib_vector_createP10ib_alloc_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN8Datafile14open_or_createEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Datafile14open_or_createEb
func F__ZN8Datafile14open_or_createEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10Tablespace12delete_filesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10Tablespace12delete_filesEv
func F__ZN10Tablespace12delete_filesEv(m *base.Module)

//go:linkname F__ZN13SysTablespace8shutdownEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN13SysTablespace8shutdownEv
func F__ZN13SysTablespace8shutdownEv(m *base.Module, l0 int32)

//go:linkname F__ZN13SysTablespace8set_sizeER8Datafile github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13SysTablespace8set_sizeER8Datafile
func F__ZN13SysTablespace8set_sizeER8Datafile(m *base.Module, l0 int32) int32

//go:linkname F__ZN13SysTablespace15check_file_specEPbm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13SysTablespace15check_file_specEPbm
func F__ZN13SysTablespace15check_file_specEPbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN13SysTablespace14open_or_createEbbPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN13SysTablespace14open_or_createEbbPm
func F__ZN13SysTablespace14open_or_createEbbPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t
func F__Z15flst_write_addrRK11buf_block_tPhjtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z9flst_initRK11buf_block_tPhP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z9flst_initRK11buf_block_tPhP5mtr_t
func F__Z9flst_initRK11buf_block_tPhP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t
func F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t
func F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t
func F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t
func F__Z14lock_prdt_lockP11buf_block_tP9lock_prdtP12dict_index_t9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t
func F__Z18lock_prdt_rec_movePK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb
func F__ZN10lock_sys_t27prdt_page_free_from_discardE9page_id_tb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__Z18buf_buddy_free_lowPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18buf_buddy_free_lowPvm
func F__Z18buf_buddy_free_lowPvm(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_page_t9read_waitEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_page_t9read_waitEP5trx_t
func F__ZN10buf_page_t9read_waitEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21buf_read_ahead_random9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z21buf_read_ahead_random9page_id_t
func F__Z21buf_read_ahead_random9page_id_t(m *base.Module, l0 int64)

//go:linkname F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD
func F__ZL17buf_read_page_low9page_id_tmP7dberr_tRN10buf_pool_t10hash_chainEP11fil_space_tRP11buf_block_tP3THD(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb
func F__Z13buf_read_page9page_id_tP7dberr_tRN10buf_pool_t10hash_chainEb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21buf_read_ahead_linear9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21buf_read_ahead_linear9page_id_t
func F__Z21buf_read_ahead_linear9page_id_t(m *base.Module, l0 int64)

//go:linkname F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t
func F__ZL21trx_undo_reuse_cachedP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t
func F__ZL15trx_undo_createP5mtr_tP7dberr_tP10trx_rseg_tPP10trx_undo_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1 github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN9log_crypt6appendEPhm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9log_crypt6appendEPhm
func F__ZN9log_crypt6appendEPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN9log_crypt6finishEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN9log_crypt6finishEv
func F__ZN9log_crypt6finishEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t7encryptEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t7encryptEv
func F__ZN5mtr_t7encryptEv(m *base.Module, l0 int32) int32

//go:linkname F__Z18fts_get_table_namePK11fts_table_tPcb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z18fts_get_table_namePK11fts_table_tPcb
func F__Z18fts_get_table_namePK11fts_table_tPcb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z19fil_page_decompressPhS_j github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19fil_page_decompressPhS_j
func F__Z19fil_page_decompressPhS_j(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc
func F__Z27dtype_get_at_most_n_mbcharsmmmmmPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F_fgetc github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_fgetc
func F_fgetc(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsIPhEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsIPhEERS0_RKT_
func F__ZN2ib6loggerlsIPhEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm
func F__Z38row_mysql_store_col_in_innobase_formatP8dfield_tPhmPKhmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t
func F__Z23row_update_prebuilt_trxP14row_prebuilt_tP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t
func F__Z20ins_node_set_new_rowP10ins_node_tP8dtuple_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t
func F__Z32row_ins_check_foreign_constraintmP14dict_foreign_tP12dict_table_tP8dtuple_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL20mem_heap_create_funcmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL20mem_heap_create_funcmm
func F__ZL20mem_heap_create_funcmm(m *base.Module, l0 int32) int32

//go:linkname F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t
func F__Z29row_ins_clust_index_entry_lowm14btr_latch_modeP12dict_index_tmP8dtuple_tmP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t
func F__Z27row_ins_sec_index_entry_lowm14btr_latch_modeP12dict_index_tP16mem_block_info_tS3_P8dtuple_tyP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32

//go:linkname F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE
func F__Z26row_vers_build_clust_v_colP8dtuple_tP12dict_index_tS2_P16mem_block_info_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE
func F__Z23row_vers_build_cur_vrowPKhP12dict_index_tPPtS2_yyP16mem_block_info_tS6_P5mtr_tP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t
func F__Z39row_vers_build_for_semi_consistent_readPKhP5mtr_tP12dict_index_tPPtPP16mem_block_info_tS8_PS0_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN5trx_t12rollback_lowEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5trx_t12rollback_lowEPKy
func F__ZN5trx_t12rollback_lowEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5trx_t8rollbackEPKy github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t8rollbackEPKy
func F__ZN5trx_t8rollbackEPKy(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_
func F__ZN13rw_trx_hash_t24eliminate_duplicates_argI27trx_roll_count_callback_argEC2EmPFcP21rw_trx_hash_element_tPS1_ES5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z25fts_optimize_remove_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z25fts_optimize_remove_tableP12dict_table_t
func F__Z25fts_optimize_remove_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__Z15fts_cache_clearP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15fts_cache_clearP11fts_cache_t
func F__Z15fts_cache_clearP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL17fts_cache_destroyP11fts_cache_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL17fts_cache_destroyP11fts_cache_t
func F__ZL17fts_cache_destroyP11fts_cache_t(m *base.Module, l0 int32)

//go:linkname F__ZL14fts_lock_tableP5trx_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14fts_lock_tableP5trx_tPKc
func F__ZL14fts_lock_tableP5trx_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15fts_init_doc_idPK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15fts_init_doc_idPK12dict_table_t
func F__Z15fts_init_doc_idPK12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZL8fts_syncP10fts_sync_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL8fts_syncP10fts_sync_tbb
func F__ZL8fts_syncP10fts_sync_tbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb
func F__ZN12ut_allocatorIP8PageBulkLb1EE8allocateEmPKS1_jbb(m *base.Module, l0 int32) int32

//go:linkname F__ZL26row_merge_file_create_modePKci github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL26row_merge_file_create_modePKci
func F__ZL26row_merge_file_create_modePKci(m *base.Module, l0 int32) int32

//go:linkname F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t
func F__Z27trx_undo_prev_version_buildPKhP12dict_index_tPtP16mem_block_info_tPPhP5mtr_tmS5_PP8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t
func F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t
func F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t
func F__Z27btr_cur_search_to_nth_levelmPK8dtuple_t14rw_lock_type_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj1ELNS_10write_typeE0EhEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t
func F__Z26btr_cur_pessimistic_updatemP9btr_cur_tPPtPP16mem_block_info_tS4_PP9big_rec_tP5upd_tmP9que_thr_tyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32) int32

//go:linkname F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t
func F__Z26btr_cur_compress_if_usefulP9btr_cur_tbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t
func F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op
func F__Z31btr_store_big_rec_extern_fieldsP10btr_pcur_tPtPK9big_rec_tP5mtr_t7blob_op(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm
func F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t
func F__Z9row_buildmPK12dict_index_tPKhPKtPK12dict_table_tPK8dtuple_tPKmPP9row_ext_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb
func F__ZL27row_rec_to_index_entry_implILb1ELi0EEP8dtuple_tPKhPK12dict_index_tPKtP16mem_block_info_tmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t
func F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t
func F__Z31row_upd_build_difference_binaryP12dict_index_tPK8dtuple_tPKhPKtbbP5trx_tP16mem_block_info_tP5TABLEP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm
func F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z8pars_sqlP11pars_info_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z8pars_sqlP11pars_info_tPKc
func F__Z8pars_sqlP11pars_info_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z16pars_info_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16pars_info_createv
func F__Z16pars_info_createv(m *base.Module) int32

//go:linkname F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm
func F__Z21pars_info_add_literalP11pars_info_tPKcPKvmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZL14dtype_sql_namejjjPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14dtype_sql_namejjjPcm
func F__ZL14dtype_sql_namejjjPcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z22dict_stats_empty_tableP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_stats_empty_tableP12dict_table_t
func F__Z22dict_stats_empty_tableP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN12dict_table_t16stats_mutex_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12dict_table_t16stats_mutex_lockEv
func F__ZN12dict_table_t16stats_mutex_lockEv(m *base.Module, l0 int32)

//go:linkname F__ZL41btr_estimate_number_of_different_key_valsP12dict_index_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL41btr_estimate_number_of_different_key_valsP12dict_index_ty
func F__ZL41btr_estimate_number_of_different_key_valsP12dict_index_ty(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj
func F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL15dict_stats_saveP12dict_table_tjy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL15dict_stats_saveP12dict_table_tjy
func F__ZL15dict_stats_saveP12dict_table_tjy(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN8ReadView4openEP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8ReadView4openEP5trx_t
func F__ZN8ReadView4openEP5trx_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL14mem_heap_allocP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL14mem_heap_allocP16mem_block_info_tm
func F__ZL14mem_heap_allocP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIjP10dict_col_tEENS_19__map_value_compareIjS4_NS_4lessIjEELb1EEENS_9allocatorIS4_EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb
func F__ZN12ut_allocatorINSt3__211__tree_nodeImPvEELb1EE8allocateEmPKS3_jbb(m *base.Module) int32

//go:linkname F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_
func F__ZNSt3__227__insertion_sort_incompleteB8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_EEbT1_SE_T0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z8cmp_datammbPKhmS0_m github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z8cmp_datammbPKhmS0_m
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm
func F__ZL19page_cur_dtuple_cmpILb1EEiRK8dtuple_tPKhRK12dict_index_tPtm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info
func F__Z26page_cur_search_with_matchPK8dtuple_t15page_cur_mode_tPtS3_P10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t
func F__Z23page_cur_insert_rec_lowPK10page_cur_tPKhPtP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z18rtr_clean_rtr_infoP8rtr_infob github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z18rtr_clean_rtr_infoP8rtr_infob
func F__Z18rtr_clean_rtr_infoP8rtr_infob(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info
func F__Z25rtr_cur_search_with_matchPK11buf_block_tP12dict_index_tPK8dtuple_t15page_cur_mode_tP10page_cur_tP8rtr_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN14TMLockTrxGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14TMLockTrxGuardD2Ev
func F__ZN14TMLockTrxGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t
func F__Z25rtr_page_get_father_blockPtP16mem_block_info_tP9btr_cur_tS3_P9que_thr_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb
func F__ZN12ut_allocatorI12node_visit_tLb1EE8allocateEmPKS0_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm
func F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z24que_graph_free_recursivePv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z24que_graph_free_recursivePv
func F__Z24que_graph_free_recursivePv(m *base.Module, l0 int32)

//go:linkname F__Z14que_graph_freeP10que_fork_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14que_graph_freeP10que_fork_t
func F__Z14que_graph_freeP10que_fork_t(m *base.Module, l0 int32)

//go:linkname F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t
func F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t
func F__ZNK10trx_rseg_t3getEP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t
func F__Z23trx_rseg_format_upgradeP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t
func F__Z22trx_rseg_header_createP11fil_space_tmyP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32

//go:linkname F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t
func F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_
func F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32

//go:linkname F__ZN14LockMultiGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN14LockMultiGuardD2Ev
func F__ZN14LockMultiGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z16lock_has_to_waitPK9ib_lock_tS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16lock_has_to_waitPK9ib_lock_tS1_
func F__Z16lock_has_to_waitPK9ib_lock_tS1_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb
func F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN5trx_t10mutex_lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t10mutex_lockEv
func F__ZN5trx_t10mutex_lockEv(m *base.Module, l0 int32)

//go:linkname F__Z9lock_waitP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z9lock_waitP9que_thr_t
func F__Z9lock_waitP9que_thr_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10lock_sys_t14deadlock_checkEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10lock_sys_t14deadlock_checkEv
func F__ZN10lock_sys_t14deadlock_checkEv(m *base.Module)

//go:linkname F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t
func F__ZL31lock_cancel_waiting_and_releaseILb0ELb1EEvP9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F__ZN9LockGuardD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN9LockGuardD2Ev
func F__ZN9LockGuardD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh
func F__Z22lock_move_rec_list_endPK11buf_block_tS1_PKh(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm
func F__ZL13lock_rec_moveR11hash_cell_tRK11buf_block_t9page_id_tRKS_S4_mm(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32)

//go:linkname F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm
func F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32)

//go:linkname F__Z28lock_update_copy_and_discardRK11buf_block_t9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z28lock_update_copy_and_discardRK11buf_block_t9page_id_t
func F__Z28lock_update_copy_and_discardRK11buf_block_t9page_id_t(m *base.Module, l0 int32, l1 int64)

//go:linkname F__Z15lock_sys_tablesP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z15lock_sys_tablesP5trx_t
func F__Z15lock_sys_tablesP5trx_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_
func F__ZN2ib6loggerlsI9lock_modeEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL10lock_grantP9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL10lock_grantP9ib_lock_t
func F__ZL10lock_grantP9ib_lock_t(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_
func F__ZNSt3__23setIP5trx_tNS_4lessIS2_EENS_9allocatorIS2_EEE7emplaceB8ne200100IJRS2_EEENS_4pairINS_21__tree_const_iteratorIS2_PNS_11__tree_nodeIS2_PvEElEEbEEDpOT_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t
func F__ZL14lock_rec_printP8_IO_FILEPK9ib_lock_tR5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t
func F__ZL16lock_table_printP8_IO_FILEPK9ib_lock_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t
func F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t
func F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z25lock_unlock_table_autoincP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z25lock_unlock_table_autoincP5trx_t
func F__Z25lock_unlock_table_autoincP5trx_t(m *base.Module, l0 int32)

//go:linkname F_ungetc github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F_ungetc
func F_ungetc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__28ios_base4InitC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNSt3__28ios_base4InitC2Ev
func F__ZNSt3__28ios_base4InitC2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm
func F__Z22dict_mem_table_add_colP12dict_table_tP16mem_block_info_tPKcmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN7btr_sea9partition5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN7btr_sea9partition5clearEv
func F__ZN7btr_sea9partition5clearEv(m *base.Module, l0 int32)

//go:linkname F__Z20btr_search_lazy_freeP12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z20btr_search_lazy_freeP12dict_index_t
func F__Z20btr_search_lazy_freeP12dict_index_t(m *base.Module, l0 int32)

//go:linkname F__ZN7btr_sea6unlockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7btr_sea6unlockEv
func F__ZN7btr_sea6unlockEv(m *base.Module)

//go:linkname F__ZN7btr_sea7disableEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN7btr_sea7disableEv
func F__ZN7btr_sea7disableEv(m *base.Module) int32

//go:linkname F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj
func F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_
func F__Z38btr_search_move_or_delete_hash_entriesP11buf_block_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z15btr_read_failed7dberr_tRK12dict_index_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z15btr_read_failed7dberr_tRK12dict_index_t
func F__Z15btr_read_failed7dberr_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb
func F__Z13btr_block_getRK12dict_index_tj14rw_lock_type_tP5mtr_tP7dberr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t
func F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t
func F__ZL19btr_page_get_parentPtP16mem_block_info_tP9btr_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t
func F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t
func F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb
func F__ZL21btr_free_but_not_rootP11buf_block_tRK5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t
func F__ZL23btr_page_reorganize_lowP10page_cur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t
func F__Z14btr_page_emptyP11buf_block_tP14page_zip_des_tP12dict_index_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15fsp_header_initP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fsp_header_initP11fil_space_tjP5mtr_t
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t
func F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z15fsp_page_createP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z15fsp_page_createP11fil_space_tjP5mtr_t
func F__Z15fsp_page_createP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj
func F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t
func F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t
func F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t
func F__ZL35fsp_try_extend_data_file_with_pagesP11fil_space_tjP11buf_block_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t
func F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t
func F__ZL21fsp_alloc_free_extentP11fil_space_tjPP11buf_block_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t
func F__Z21fseg_n_reserved_pagesRK11buf_block_tPKhPjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb
func F__Z14fseg_free_pagePhP11fil_space_tjP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb
func F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page
func F__Z20fsp_traverse_extentsP11fil_space_tPjP5mtr_tP17fsp_xdes_old_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN11fil_space_t15garbage_collectEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11fil_space_t15garbage_collectEb
func F__ZN11fil_space_t15garbage_collectEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE
func F__ZL31scan_system_tablespace_metadataP12dict_table_tNSt3__28functionIF7dberr_tyN3st_4spanIKcEEEEE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t
func F__ZN17SpaceDefragmenter16defragment_tableEPK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t
func F__ZL15fsp_shrink_listP11buf_block_ttjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14fsp_xdes_resetjjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL14fsp_xdes_resetjjP5mtr_t
func F__ZL14fsp_xdes_resetjjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN17fsp_xdes_old_pageD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17fsp_xdes_old_pageD2Ev
func F__ZN17fsp_xdes_old_pageD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN11buf_dblwr_t21flush_buffered_writesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11buf_dblwr_t21flush_buffered_writesEv
func F__ZN11buf_dblwr_t21flush_buffered_writesEv(m *base.Module)

//go:linkname F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE13emplace_frontIJRS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_
func F__ZNSt3__214__split_bufferIPPh12ut_allocatorIS2_Lb1EEE12emplace_backIJS2_EEEvDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z25fil_space_read_crypt_datamPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25fil_space_read_crypt_datamPKh
func F__Z25fil_space_read_crypt_datamPKh(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_
func F__Z17fil_space_decryptjjP17fil_space_crypt_tPhmS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z17fil_space_decryptPK11fil_space_tPhS2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17fil_space_decryptPK11fil_space_tPhS2_
func F__Z17fil_space_decryptPK11fil_space_tPhS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z24fil_crypt_set_thread_cntj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z24fil_crypt_set_thread_cntj
func F__Z24fil_crypt_set_thread_cntj(m *base.Module, l0 int32)

//go:linkname F__ZN2ib6loggerlsIbEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsIbEERS0_RKT_
func F__ZN2ib6loggerlsIbEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z31fil_space_verify_crypt_checksumPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z31fil_space_verify_crypt_checksumPKhm
func F__Z31fil_space_verify_crypt_checksumPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb
func F__ZN20fsp_binlog_page_fifo9get_entryEyyjbb(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry
func F__ZN20fsp_binlog_page_fifo12release_pageEP21fsp_binlog_page_entry(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb
func F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN20fsp_binlog_page_fifo14free_page_listEy github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20fsp_binlog_page_fifo14free_page_listEy
func F__ZN20fsp_binlog_page_fifo14free_page_listEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb
func F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m *base.Module, l0 int64, l1 int32, l2 int32) int64

//go:linkname F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS
func F__ZN17ibb_file_oob_refs22update_earliest_xa_refEyP7LF_PINS(m *base.Module, l0 int64, l1 int32)

//go:linkname F__Z27fsp_binlog_tablespace_closey github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z27fsp_binlog_tablespace_closey
func F__Z27fsp_binlog_tablespace_closey(m *base.Module, l0 int64)

//go:linkname F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS
func F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy
func F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int32

//go:linkname F__ZL17alloc_oob_contextj github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL17alloc_oob_contextj
func F__ZL17alloc_oob_contextj(m *base.Module) int32

//go:linkname F__ZL18mlog_decode_varintPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL18mlog_decode_varintPKh
func F__ZL18mlog_decode_varintPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty
func F__ZN10recv_sys_t11recover_lowERKNSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEER5mtr_tP11buf_block_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32

//go:linkname F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty
func F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32

//go:linkname F__ZN10recv_sys_t5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10recv_sys_t5closeEv
func F__ZN10recv_sys_t5closeEv(m *base.Module)

//go:linkname F__ZN11page_recv_t6recs_t5clearEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11page_recv_t6recs_t5clearEv
func F__ZN11page_recv_t6recs_t5clearEv(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE
func F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE(m *base.Module, l0 int32)

//go:linkname F__ZN10recv_sys_t15garbage_collectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10recv_sys_t15garbage_collectEv
func F__ZN10recv_sys_t15garbage_collectEv(m *base.Module)

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE21__emplace_unique_implIJNS_4pairIS3_yEEEEENSD_INS_15__tree_iteratorIS4_PNS_11__tree_nodeIS4_PvEElEEbEEDpOT_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10recv_sys_t10parse_initE9page_id_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t10parse_initE9page_id_t
func F__ZN10recv_sys_t10parse_initE9page_id_t(m *base.Module, l0 int64)

//go:linkname F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb
func F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZL11log_unknownv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL11log_unknownv
func F__ZL11log_unknownv(m *base.Module) int32

//go:linkname F__ZL23store_freed_or_init_rec9page_id_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL23store_freed_or_init_rec9page_id_tb
func F__ZL23store_freed_or_init_rec9page_id_tb(m *base.Module, l0 int64, l1 int32)

//go:linkname F__ZL14log_parse_file9page_id_tbhPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL14log_parse_file9page_id_tbhPKhj
func F__ZL14log_parse_file9page_id_tbhPKhj(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL20log_record_corruptedv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL20log_record_corruptedv
func F__ZL20log_record_corruptedv(m *base.Module) int32

//go:linkname F__ZL21log_page_id_corruptedv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL21log_page_id_corruptedv
func F__ZL21log_page_id_corruptedv(m *base.Module) int32

//go:linkname F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t
func F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m *base.Module, l0 int64, l1 int32) int32

//go:linkname F__ZN10recv_sys_t14set_corrupt_fsEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10recv_sys_t14set_corrupt_fsEv
func F__ZN10recv_sys_t14set_corrupt_fsEv(m *base.Module)

//go:linkname F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj
func F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZL18fil_node_open_fileP10fil_node_tPKhb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL18fil_node_open_fileP10fil_node_tPKhb
func F__ZL18fil_node_open_fileP10fil_node_tPKhb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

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

//go:linkname F__ZN11fil_space_t4openEb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11fil_space_t4openEb
func F__ZN11fil_space_t4openEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN11fil_space_t5closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t5closeEv
func F__ZN11fil_space_t5closeEv(m *base.Module, l0 int32)

//go:linkname F__ZN11fil_space_t4dropEjP13pfs_os_file_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN11fil_space_t4dropEjP13pfs_os_file_t
func F__ZN11fil_space_t4dropEjP13pfs_os_file_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z15fil_crypt_checkP17fil_space_crypt_tPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15fil_crypt_checkP17fil_space_crypt_tPKc
func F__Z15fil_crypt_checkP17fil_space_crypt_tPKc(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z18os_file_flush_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z18os_file_flush_funci
func F__Z18os_file_flush_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z18os_file_close_funci github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18os_file_close_funci
func F__Z18os_file_close_funci(m *base.Module, l0 int32) int32

//go:linkname F__Z16os_file_get_sizei github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_get_sizei
func F__Z16os_file_get_sizei(m *base.Module, l0 int32) int64

//go:linkname F__Z16os_file_set_sizePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z16os_file_set_sizePKciyb
func F__Z16os_file_set_sizePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t
func F__ZL10os_file_ioRK9IORequestiPvmyP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32

//go:linkname F__Z17os_file_read_funcRK9IORequestiPvymPm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z17os_file_read_funcRK9IORequestiPvymPm
func F__Z17os_file_read_funcRK9IORequestiPvymPm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname F__Z16os_file_truncatePKciyb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16os_file_truncatePKciyb
func F__Z16os_file_truncatePKciyb(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZN8io_slotsD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN8io_slotsD2Ev
func F__ZN8io_slotsD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z35os_aio_wait_until_no_pending_writesb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z35os_aio_wait_until_no_pending_writesb
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t19page_cleaner_wakeupEb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t19page_cleaner_wakeupEb
func F__ZN10buf_pool_t19page_cleaner_wakeupEb(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t
func F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m *base.Module, l0 int32)

//go:linkname F__Z19log_make_checkpointv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19log_make_checkpointv
func F__Z19log_make_checkpointv(m *base.Module)

//go:linkname F__ZNK15mtr_memo_slot_t7releaseEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK15mtr_memo_slot_t7releaseEv
func F__ZNK15mtr_memo_slot_t7releaseEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_tD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_tD2Ev
func F__ZN5mtr_tD2Ev(m *base.Module, l0 int32)

//go:linkname F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE
func F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty
func F__ZN10buf_pool_t22insert_into_flush_listEP10buf_page_tP11buf_block_ty(m *base.Module, l0 int32, l1 int32, l2 int64)

//go:linkname F__ZN5mtr_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6commitEv
func F__ZN5mtr_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN5mtr_t8do_writeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN5mtr_t8do_writeEv
func F__ZN5mtr_t8do_writeEv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t6crc32cEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t6crc32cEv
func F__ZN5mtr_t6crc32cEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN5mtr_t21rollback_to_savepointEmm github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN5mtr_t21rollback_to_savepointEmm
func F__ZN5mtr_t21rollback_to_savepointEmm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEj
func F__ZN5mtr_t12x_lock_spaceEj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17small_vector_base9grow_by_1EPvm github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17small_vector_base9grow_by_1EPvm
func F__ZN17small_vector_base9grow_by_1EPvm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t12x_lock_spaceEP11fil_space_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t12x_lock_spaceEP11fil_space_t
func F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t
func F__ZN5mtr_t18upgrade_buffer_fixEm14rw_lock_type_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh32EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t6memsetEPK11buf_block_tmmh github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t6memsetEPK11buf_block_tmmh
func F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t
func F__Z22page_copy_rec_list_endP11buf_block_tS0_PhP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm
func F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t
func F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32)

//go:linkname F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t
func F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t
func F__Z23dict_getnext_system_lowP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t
func F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh
func F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z31dict_get_and_save_data_dir_pathP12dict_table_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z31dict_get_and_save_data_dir_pathP12dict_table_t
func F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m *base.Module, l0 int32)

//go:linkname F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t
func F__ZN10dict_sys_t10load_tableERKN3st_4spanIKcEE17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z24dict_tables_have_same_dbPKcS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24dict_tables_have_same_dbPKcS0_
func F__Z24dict_tables_have_same_dbPKcS0_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm
func F__Z21dict_table_has_columnPK12dict_table_tRK25st_mysql_const_lex_stringm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_sys_t9lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10dict_sys_t9lock_waitEv
func F__ZN10dict_sys_t9lock_waitEv(m *base.Module)

//go:linkname F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t
func F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10dict_sys_t6removeEP12dict_table_tbb github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN10dict_sys_t6removeEP12dict_table_tbb
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb
func F__ZN12ut_allocatorINSt3__219__forward_list_nodeI12dict_v_idx_tPvEELb1EE8allocateEmPKS4_jbb(m *base.Module, l0 int32) int32

//go:linkname F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb
func F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm
func F__Z25dict_index_build_node_ptrPK12dict_index_tPKhmP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZL13dtuple_createP16mem_block_info_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL13dtuple_createP16mem_block_info_tm
func F__ZL13dtuple_createP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL32row_log_table_apply_convert_mrecPKhP12dict_index_tPKtP9row_log_tP16mem_block_info_tP7dberr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL32row_log_table_apply_convert_mrecPKhP12dict_index_tPKtP9row_log_tP16mem_block_info_tP7dberr_t
func F__ZL32row_log_table_apply_convert_mrecPKhP12dict_index_tPKtP9row_log_tP16mem_block_info_tP7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__Z26rec_get_nth_field_offs_oldPKhmPm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z26rec_get_nth_field_offs_oldPKhmPm
func F__Z26rec_get_nth_field_offs_oldPKhmPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z21rec_init_offsets_tempPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE17rec_comp_status_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z21rec_init_offsets_tempPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE17rec_comp_status_t
func F__Z21rec_init_offsets_tempPKhPK12dict_index_tPtmPKN10dict_col_t5def_tE17rec_comp_status_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt
func F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z12rec_validatePKhPKt github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z12rec_validatePKhPKt
func F__Z12rec_validatePKhPKt(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z13rec_print_oldP8_IO_FILEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z13rec_print_oldP8_IO_FILEPKh
func F__Z13rec_print_oldP8_IO_FILEPKh(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t
func F__ZL27page_zip_compress_write_logP11buf_block_tP12dict_index_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t
func F__Z18page_zip_write_recP11buf_block_tPKhPK12dict_index_tPKtmP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t
func F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)

//go:linkname F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t
func F__Z24page_zip_rec_set_deletedP11buf_block_tPhbP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb
func F__Z19page_zip_reorganizeP11buf_block_tP12dict_index_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN15page_hash_latch14read_lock_waitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN15page_hash_latch14read_lock_waitEv
func F__ZN15page_hash_latch14read_lock_waitEv(m *base.Module, l0 int32)

//go:linkname F__Z21buf_page_is_corruptedbPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z21buf_page_is_corruptedbPKhj
func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN10buf_pool_t8withdrawER10buf_page_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10buf_pool_t8withdrawER10buf_page_t
func F__ZN10buf_pool_t8withdrawER10buf_page_t(m *base.Module, l0 int32) int32

//go:linkname F__ZN10buf_pool_t8io_buf_t7reserveEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t8io_buf_t7reserveEb
func F__ZN10buf_pool_t8io_buf_t7reserveEb(m *base.Module, l0 int32) int32

//go:linkname F__Z13buf_page_freeP11fil_space_tjP5mtr_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z13buf_page_freeP11fil_space_tjP5mtr_t
func F__Z13buf_page_freeP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z18buf_zip_decompressP11buf_block_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z18buf_zip_decompressP11buf_block_tb
func F__Z18buf_zip_decompressP11buf_block_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_
func F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE
func F__ZN10buf_pool_t5unzipEP10buf_page_tRNS_10hash_chainE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE10x_lock_tryEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11fil_space_t9free_pageILb0EEEvj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11fil_space_t9free_pageILb0EEEvj
func F__ZN11fil_space_t9free_pageILb0EEEvj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t
func F__ZL19buf_page_create_low9page_id_tmP5mtr_tP11buf_block_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNSt3__26__treeIP12dict_index_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNSt3__26__treeIP12dict_index_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE
func F__ZNSt3__26__treeIP12dict_index_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z30buf_page_verify_crypt_checksumPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z30buf_page_verify_crypt_checksumPKhj
func F__Z30buf_page_verify_crypt_checksumPKhj(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z22buf_LRU_get_free_block11buf_LRU_get github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z22buf_LRU_get_free_block11buf_LRU_get
func F__Z22buf_LRU_get_free_block11buf_LRU_get(m *base.Module, l0 int32) int32

//go:linkname F__Z17buf_LRU_free_pageP10buf_page_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z17buf_LRU_free_pageP10buf_page_tb
func F__Z17buf_LRU_free_pageP10buf_page_tb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb
func F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m *base.Module, l0 int32)

//go:linkname F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv
func F__ZN8sux_lockI14ssux_lock_implILb1EEE4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t10free_blockEP11buf_block_t github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN10buf_pool_t10free_blockEP11buf_block_t
func F__ZN10buf_pool_t10free_blockEP11buf_block_t(m *base.Module, l0 int32)

//go:linkname F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj
func F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z26mem_heap_create_block_funcP16mem_block_info_tmm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z26mem_heap_create_block_funcP16mem_block_info_tmm
func F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z19mem_heap_block_freeP16mem_block_info_tS0_ github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z19mem_heap_block_freeP16mem_block_info_tS0_
func F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z18srv_purge_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18srv_purge_shutdownv
func F__Z18srv_purge_shutdownv(m *base.Module)

//go:linkname F__ZN17group_commit_lockC2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17group_commit_lockC2Ev
func F__ZN17group_commit_lockC2Ev(m *base.Module, l0 int32)

//go:linkname F__ZN17group_commit_lock11set_pendingEy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN17group_commit_lock11set_pendingEy
func F__ZN17group_commit_lock11set_pendingEy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN17group_commit_lock7releaseEy github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN17group_commit_lock7releaseEy
func F__ZN17group_commit_lock7releaseEy(m *base.Module, l0 int32, l1 int64) int64

//go:linkname F__ZN10log_file_t5writeEyN3st_4spanIKhEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN10log_file_t5writeEyN3st_4spanIKhEE
func F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname F__ZN5log_t10close_fileEb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5log_t10close_fileEb
func F__ZN5log_t10close_fileEb(m *base.Module)

//go:linkname F__Z11log_get_lsnv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z11log_get_lsnv
func F__Z11log_get_lsnv(m *base.Module) int64

//go:linkname F__Z15log_write_up_toybPK19completion_callback github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z15log_write_up_toybPK19completion_callback
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32)

//go:linkname F__Z24log_buffer_flush_to_diskb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z24log_buffer_flush_to_diskb
func F__Z24log_buffer_flush_to_diskb(m *base.Module, l0 int32)

//go:linkname F__Z27log_write_and_flush_preparev github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z27log_write_and_flush_preparev
func F__Z27log_write_and_flush_preparev(m *base.Module)

//go:linkname F__Z19log_write_and_flushv github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z19log_write_and_flushv
func F__Z19log_write_and_flushv(m *base.Module)

//go:linkname F__Z14log_free_checkv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z14log_free_checkv
func F__Z14log_free_checkv(m *base.Module)

//go:linkname F__Z37logs_empty_and_mark_files_at_shutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z37logs_empty_and_mark_files_at_shutdownv
func F__Z37logs_empty_and_mark_files_at_shutdownv(m *base.Module) int64

//go:linkname F__ZN10dict_sys_t4lockEv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN10dict_sys_t4lockEv
func F__ZN10dict_sys_t4lockEv(m *base.Module)

//go:linkname F__Z18innodb_preshutdownv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z18innodb_preshutdownv
func F__Z18innodb_preshutdownv(m *base.Module)

//go:linkname F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_
func F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t
func F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN12recovery_mdlD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN12recovery_mdlD2Ev
func F__ZN12recovery_mdlD2Ev(m *base.Module, l0 int32) int32

//go:linkname F__Z10trx_createv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10trx_createv
func F__Z10trx_createv(m *base.Module) int32

//go:linkname F__ZN5trx_t4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN5trx_t4freeEv
func F__ZN5trx_t4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN5trx_t13release_locksEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN5trx_t13release_locksEv
func F__ZN5trx_t13release_locksEv(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t4findEP5trx_tyb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t4findEP5trx_tyb
func F__ZN13rw_trx_hash_t4findEP5trx_tyb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm
func F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN9mtr_buf_t4pushEPKhj github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN9mtr_buf_t4pushEPKhj
func F__ZN9mtr_buf_t4pushEPKhj(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN5trx_t6commitEv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5trx_t6commitEv
func F__ZN5trx_t6commitEv(m *base.Module, l0 int32)

//go:linkname F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_
func F__ZN13rw_trx_hash_t7iterateEP5trx_tPFcPvS2_ES2_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__Z28trx_start_if_not_started_lowP5trx_tb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z28trx_start_if_not_started_lowP5trx_tb
func F__Z28trx_start_if_not_started_lowP5trx_tb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z21trx_start_for_ddl_lowP5trx_t github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z21trx_start_for_ddl_lowP5trx_t
func F__Z21trx_start_for_ddl_lowP5trx_t(m *base.Module, l0 int32)

//go:linkname F__Z21fts_ast_string_createPKhm github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z21fts_ast_string_createPKhm
func F__Z21fts_ast_string_createPKhm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z19fts0t_create_bufferP8_IO_FILEiPv github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z19fts0t_create_bufferP8_IO_FILEiPv
func F__Z19fts0t_create_bufferP8_IO_FILEiPv(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL14yy_fatal_errorPKcPv_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL14yy_fatal_errorPKcPv_2
func F__ZL14yy_fatal_errorPKcPv_2(m *base.Module, l0 int32)

//go:linkname F__ZL22fts_query_union_doc_idP11fts_query_tyf github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL22fts_query_union_doc_idP11fts_query_tyf
func F__ZL22fts_query_union_doc_idP11fts_query_tyf(m *base.Module, l0 int32, l1 int64, l2 float32)

//go:linkname F__ZL19i_s_cmpmem_fill_lowP3THDP10TABLE_LISTP4Itemm github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZL19i_s_cmpmem_fill_lowP3THDP10TABLE_LISTP4Itemm
func F__ZL19i_s_cmpmem_fill_lowP3THDP10TABLE_LISTP4Itemm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm
func F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z10thd_to_trxPK3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z10thd_to_trxPK3THD
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z15dtype_get_mblenmmPjS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__Z15dtype_get_mblenmmPjS_
func F__Z15dtype_get_mblenmmPjS_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__Z21innobase_trx_allocateP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z21innobase_trx_allocateP3THD
func F__Z21innobase_trx_allocateP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z11current_trxv github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__Z11current_trxv
func F__Z11current_trxv(m *base.Module) int32

//go:linkname F__ZL16check_trx_existsP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16check_trx_existsP3THD
func F__ZL16check_trx_existsP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z20normalize_table_namePcmPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z20normalize_table_namePcmPKc
func F__Z20normalize_table_namePcmPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z33get_innobase_type_from_mysql_typePjPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z33get_innobase_type_from_mysql_typePjPK5Field
func F__Z33get_innobase_type_from_mysql_typePjPK5Field(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsImEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN2ib6loggerlsImEERS0_RKT_
func F__ZN2ib6loggerlsImEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__Z11ib_senderrfP3THD14ib_log_level_tjz github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z11ib_senderrfP3THD14ib_log_level_tjz
func F__Z11ib_senderrfP3THD14ib_log_level_tjz(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11ha_innobase8info_lowEjb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11ha_innobase8info_lowEjb
func F__ZN11ha_innobase8info_lowEjb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZL27convert_error_code_to_mysql7dberr_tmP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL27convert_error_code_to_mysql7dberr_tmP3THD
func F__ZL27convert_error_code_to_mysql7dberr_tmP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsIyEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN2ib6loggerlsIyEERS0_RKT_
func F__ZN2ib6loggerlsIyEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_
func F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t
func F__ZL20get_foreign_key_infoP3THDP14dict_foreign_t(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE
func F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_
func F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev
func F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m *base.Module, l0 int32) int32

//go:linkname F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string
func F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN7ha_tina16init_tina_writerEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN7ha_tina16init_tina_writerEv
func F__ZN7ha_tina16init_tina_writerEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN7ha_tina12encode_quoteEPKh github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN7ha_tina12encode_quoteEPKh
func F__ZN7ha_tina12encode_quoteEPKh(m *base.Module, l0 int32) int32

//go:linkname F__ZL10free_shareP13st_tina_share github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL10free_shareP13st_tina_share
func F__ZL10free_shareP13st_tina_share(m *base.Module, l0 int32) int32

//go:linkname F__ZN7ha_tinaD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN7ha_tinaD2Ev
func F__ZN7ha_tinaD2Ev(m *base.Module, l0 int32) int32

//go:linkname F_hp_search github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F_hp_search
func F_hp_search(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_hp_rb_make_key github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F_hp_rb_make_key
func F_hp_rb_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F_hp_free github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F_hp_free
func F_hp_free(m *base.Module, l0 int32)

//go:linkname F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO
func F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string
func F__ZNK29Item_splocal_assoc_array_base17is_element_existsEP3THDPK15Field_compositeRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN38Item_splocal_assoc_array_element_field9set_valueEP3THDP11sp_rcontextPP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN38Item_splocal_assoc_array_element_field9set_valueEP3THDP11sp_rcontextPP4Item
func F__ZN38Item_splocal_assoc_array_element_field9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Item_method_funcI14Item_long_funcE14append_for_logEP3THDP6String github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Item_method_funcI14Item_long_funcE14append_for_logEP3THDP6String
func F__ZN16Item_method_funcI14Item_long_funcE14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN5Inet612ascii_to_fbtEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN5Inet612ascii_to_fbtEPKcm
func F__ZN5Inet612ascii_to_fbtEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK5Inet69to_stringEPcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Inet69to_stringEPcm
func F__ZNK5Inet69to_stringEPcm(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZL5inet4v github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZL5inet4v
func F__ZL5inet4v(m *base.Module) int32

//go:linkname F__ZL5inet6v github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZL5inet6v
func F__ZL5inet6v(m *base.Module) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI5Inet420Type_collection_inetE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item
func F__ZN16Type_handler_fbtI5Inet620Type_collection_inetE3Fbt42fix_fields_maybe_null_on_conversion_to_fbtEP4Item(m *base.Module, l0 int32) int32

//go:linkname F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i
func F__ZNK20Type_collection_uuid13find_in_arrayEPK12Type_handlerS2_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9singletonEv(m *base.Module) int32

//go:linkname F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_
func F__ZN4UUIDILb0EE3cmpERK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE3Fbt14make_from_itemEP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE
func F__ZN16Type_handler_fbtI4UUIDILb1EE20Type_collection_uuidE9Field_fbt13store_warningERK7ErrConvN21Sql_state_errno_level18enum_warning_levelE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZL15send_user_statsP3THDP7st_hashP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZL15send_user_statsP3THDP7st_hashP5TABLE
func F__ZL15send_user_statsP3THDP7st_hashP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j
func F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket
func F__ZN8MDL_lock13remove_ticketEP7LF_PINSMS_NS_11Ticket_listEP10MDL_ticket(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11MDL_context12acquire_lockEP11MDL_requestd github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11MDL_context12acquire_lockEP11MDL_requestd
func F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname F__ZN11MDL_context12release_lockEP10MDL_ticket github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context12release_lockEP10MDL_ticket
func F__ZN11MDL_context12release_lockEP10MDL_ticket(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11MDL_context14get_lock_ownerEP7MDL_key github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11MDL_context14get_lock_ownerEP7MDL_key
func F__ZN11MDL_context14get_lock_ownerEP7MDL_key(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10JOIN_CACHE4initEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10JOIN_CACHE4initEb
func F__ZN10JOIN_CACHE4initEb(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN10DsMrr_impl11dsmrr_closeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN10DsMrr_impl11dsmrr_closeEv
func F__ZN10DsMrr_impl11dsmrr_closeEv(m *base.Module, l0 int32)

//go:linkname F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION
func F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname F__ZN19engine_option_value4linkEPPS_S1_ github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN19engine_option_value4linkEPPS_S1_
func F__ZN19engine_option_value4linkEPPS_S1_(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__Z25free_sysvar_table_optionsP25st_ha_create_table_option github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__Z25free_sysvar_table_optionsP25st_ha_create_table_option
func F__Z25free_sysvar_table_optionsP25st_ha_create_table_option(m *base.Module, l0 int32)

//go:linkname F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root
func F__Z20merge_engine_optionsP19engine_option_valueS0_PS0_P11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN10Apc_target20process_apc_requestsEb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN10Apc_target20process_apc_requestsEb
func F__ZN10Apc_target20process_apc_requestsEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer12start_objectEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN11Json_writer12start_objectEv
func F__ZN11Json_writer12start_objectEv(m *base.Module, l0 int32)

//go:linkname F__ZN11Json_writer13start_elementEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN11Json_writer13start_elementEv
func F__ZN11Json_writer13start_elementEv(m *base.Module, l0 int32)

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

//go:linkname F__ZN11Json_writer8add_sizeEx github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer8add_sizeEx
func F__ZN11Json_writer8add_sizeEx(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZN11Json_writer7add_strEPKcm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer7add_strEPKcm
func F__ZN11Json_writer7add_strEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN11Json_writer8add_boolEb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN11Json_writer8add_boolEb
func F__ZN11Json_writer8add_boolEb(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN11Json_writer7add_strEPKc
func F__ZN11Json_writer7add_strEPKc(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN21rpl_binlog_state_base4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN21rpl_binlog_state_base4freeEv
func F__ZN21rpl_binlog_state_base4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid
func F__ZN21rpl_binlog_state_base13update_nolockEPK8rpl_gtid(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj
func F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN13Explain_query12send_explainEP3THDb github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN13Explain_query12send_explainEP3THDb
func F__ZN13Explain_query12send_explainEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Explain_table_access13print_explainEP18select_result_sinkhbjPKcbb github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN20Explain_table_access13print_explainEP18select_result_sinkhbjPKcbb
func F__ZN20Explain_table_access13print_explainEP18select_result_sinkhbjPKcbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort
func F__ZN21Explain_aggr_filesortC2EP11st_mem_rootbP8Filesort(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN20Explain_table_access10push_extraE17explain_extra_tag github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN20Explain_table_access10push_extraE17explain_extra_tag
func F__ZN20Explain_table_access10push_extraE17explain_extra_tag(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj
func F__ZN17Explain_index_use3setEP11st_mem_rootP6st_keyj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN11String_list10append_strEP11st_mem_rootPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN11String_list10append_strEP11st_mem_rootPKc
func F__ZN11String_list10append_strEP11st_mem_rootPKc(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root
func F__Z34create_explain_query_if_not_existsP3LEXP11st_mem_root(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z24process_gap_time_trackerP3THDy github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z24process_gap_time_trackerP3THDy
func F__Z24process_gap_time_trackerP3THDy(m *base.Module, l0 int32, l1 int64)

//go:linkname F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st
func F__ZNK45Lex_exact_charset_extended_collation_attrs_st25resolved_to_character_setEP8Sql_usedRK24Charset_collation_map_stPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context
func F__ZNK48Lex_extended_charset_extended_collation_attrs_st19resolved_to_contextEP8Sql_usedRK24Charset_collation_map_stRK25Charset_collation_context(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZNK5Float9to_stringEP6Stringj github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK5Float9to_stringEP6Stringj
func F__ZNK5Float9to_stringEP6Stringj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN4VDecC2EP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN4VDecC2EP4Item
func F__ZN4VDecC2EP4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj
func F__ZNK33Timestamp_or_zero_datetime_native13save_in_fieldEP5Fieldj(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_
func F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__ZNK4Time9to_nativeEP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK4Time9to_nativeEP6Nativej
func F__ZNK4Time9to_nativeEP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm
func F__ZN8Temporal26add_nanoseconds_with_roundEP3THDPi16date_conv_mode_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim
func F__ZN8Temporal38datetime_add_nanoseconds_or_invalidateEP3THDPim(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler
func F__ZN30Type_handler_hybrid_field_type24aggregate_for_comparisonEPK12Type_handler(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_ github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_
func F__ZN30Type_handler_hybrid_field_type20aggregate_for_num_opEPK15Type_aggregatorPK12Type_handlerS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt
func F__ZL14new_Field_timeP11st_mem_rootPhS1_hN5Field5utypeEPK25st_mysql_const_lex_stringt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p7.F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE
func F__ZNK12Type_handler25make_and_init_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t
func F__ZNK12Type_handler23Item_get_date_with_warnEP3THDP4ItemP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__ZN4DateC2EP3THDP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN4DateC2EP3THDP4Item
func F__ZN4DateC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej
func F__ZNK29Type_handler_timestamp_common14TIME_to_nativeEP3THDPK13st_mysql_timeP6Nativej(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb
func F__ZN38Timestamp_or_zero_datetime_native_nullC2EP3THDP4Itemb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list
func F__ZN22Type_handler_composite37sp_variable_declarations_row_finalizeEP3THDP3LEXiP19Row_definition_list(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN14Item_composite19illegal_method_callEPKc github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN14Item_composite19illegal_method_callEPKc
func F__ZN14Item_composite19illegal_method_callEPKc(m *base.Module)

//go:linkname F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field
func F__ZN24Type_handler_json_common25has_json_valid_constraintEPK5Field(m *base.Module, l0 int32) int32

//go:linkname F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item
func F__ZN21Type_handler_geometry25check_type_geom_or_binaryERK25st_mysql_const_lex_stringPK4Item(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN12Field_vector18report_wrong_valueERK7ErrConv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN12Field_vector18report_wrong_valueERK7ErrConv
func F__ZN12Field_vector18report_wrong_valueERK7ErrConv(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z16tc_release_tableP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z16tc_release_tableP5TABLE
func F__Z16tc_release_tableP5TABLE(m *base.Module, l0 int32)

//go:linkname F__ZL26tdc_delete_share_from_hashP11TDC_element github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZL26tdc_delete_share_from_hashP11TDC_element
func F__ZL26tdc_delete_share_from_hashP11TDC_element(m *base.Module, l0 int32)

//go:linkname F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2 github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2
func F__ZL16encryption_cryptPKhjPhPjS0_jS0_jijj_2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi
func F__Z8do_cryptPKhjPhPjP20st_encryption_schemejjjyi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32

//go:linkname F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv
func F__ZN3LEX45check_cte_dependencies_and_resolve_referencesEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11With_clause5printEP3THDP6String15enum_query_type github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11With_clause5printEP3THDP6String15enum_query_type
func F__ZN11With_clause5printEP3THDP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname F__ZN8SEQUENCE18read_stored_valuesEP5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8SEQUENCE18read_stored_valuesEP5TABLE
func F__ZN8SEQUENCE18read_stored_valuesEP5TABLE(m *base.Module, l0 int32, l1 int32) int32

//go:linkname F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table
func F__ZN3THD20open_temporary_tableEP15TMP_TABLE_SHARERK15Lex_ident_table(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE github.com/masahitojp/mariamem/internal/generatedgo/code/p8.F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE
func F__ZN3THD20find_temporary_tableEPKcjNS_21Temporary_table_stateE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZL14parse_networksPKcPP6subnetPm github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZL14parse_networksPKcPP6subnetPm
func F__ZL14parse_networksPKcPP6subnetPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv
func F__ZN18table_value_constr26to_be_wrapped_as_with_tailEv(m *base.Module, l0 int32) int32

//go:linkname F__ZN11Json_writer14add_table_nameEPK5TABLE github.com/masahitojp/mariamem/internal/generatedgo/code/p0.F__ZN11Json_writer14add_table_nameEPK5TABLE
func F__ZN11Json_writer14add_table_nameEPK5TABLE(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZN11Json_writer7add_strEP4Item github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN11Json_writer7add_strEP4Item
func F__ZN11Json_writer7add_strEP4Item(m *base.Module, l0 int32, l1 int32)

//go:linkname F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy
func F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64)

//go:linkname F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr
func F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule
func F__Z10print_warnP3THDj14opt_hints_enumbPK13Lex_ident_sysS4_S4_PK21Printable_parser_rule(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb
func F__Z13find_qb_hintsP13Parse_contextRK13Lex_ident_sys14opt_hints_enumb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname F__ZN8Sql_pathaSERKS_ github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZN8Sql_pathaSERKS_
func F__ZN8Sql_pathaSERKS_(m *base.Module, l0 int32, l1 int32)

//go:linkname F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb
func F__ZNK8Sql_path21try_resolve_in_schemaEP3THDRK23Lex_ident_db_normalizedP7sp_namePPK10Sp_handlerP23Database_qualified_namePb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname F__ZN8Sql_path4freeEv github.com/masahitojp/mariamem/internal/generatedgo/code/p6.F__ZN8Sql_path4freeEv
func F__ZN8Sql_path4freeEv(m *base.Module, l0 int32)

//go:linkname F__ZNK8Sql_path11lex_cstringEP11st_mem_root github.com/masahitojp/mariamem/internal/generatedgo/code/p4.F__ZNK8Sql_path11lex_cstringEP11st_mem_root
func F__ZNK8Sql_path11lex_cstringEP11st_mem_root(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string
func F__ZN20Sql_path_instant_setC2EP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname F__ZN20Sql_path_instant_setD2Ev github.com/masahitojp/mariamem/internal/generatedgo/code/p1.F__ZN20Sql_path_instant_setD2Ev
func F__ZN20Sql_path_instant_setD2Ev(m *base.Module, l0 int32)

//go:linkname F__Z10MYSQLparseP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p2.F__Z10MYSQLparseP3THD
func F__Z10MYSQLparseP3THD(m *base.Module, l0 int32) int32

//go:linkname F__Z8ORAparseP3THD github.com/masahitojp/mariamem/internal/generatedgo/code/p3.F__Z8ORAparseP3THD
func F__Z8ORAparseP3THD(m *base.Module, l0 int32) int32
