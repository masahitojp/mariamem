package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_logger_printf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v5 = m.G0
	v7 = v5 - int32(1040)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	v11 = v7 + int32(16)
	v16 = F_my_vsnprintf(m, v11, int32(1024), l1, l2)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if base.Ui32(int32(1023)) <= base.Ui32(v16) {
			v22 = int32(1023)
		} else {
			v22 = v16
		}
		v23 = F_logger_write(m, l0, v11, v22)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(1040)
			return v23
		}
	}
}
func F_logger_resize_buffer(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	if base.Ui32(l1-int32(1)) < base.Ui32(int32(1023)) {
		v11 = int32(1024)
	} else {
		v11 = l1
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v12 != 0 {
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 8)))
		v14 = base.I64_extend_i32_u(v11)
		if base.Ui64(v13) < base.Ui64(v14) {
			v16 = v13
		} else {
			v16 = v14
		}
		v18 = base.I32_wrap_i64(v16)
	} else {
		v18 = v11
	}
	v22 = l0 + int32(700)
	v23 = F___pthread_mutex_lock(m, v22)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
	if v24 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = v18
		if v18 == int32(0) {
			v41 = F___pthread_mutex_unlock(m, v22)
			mBase = m.M
			return int32(0)
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
			v51 = F_init_io_cache_ext(m, l0+int32(8), v46, v18, int32(2), v48, int32(0), int32(20))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v53 = F___pthread_mutex_unlock(m, v22)
				mBase = m.M
				return v51
			}
		}
	} else {
		v29 = F_end_io_cache(m, l0+int32(8))
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v29 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4))) = v18
				if v18 == int32(0) {
					v41 = F___pthread_mutex_unlock(m, v22)
					mBase = m.M
					return int32(0)
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
					v51 = F_init_io_cache_ext(m, l0+int32(8), v46, v18, int32(2), v48, int32(0), int32(20))
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = F___pthread_mutex_unlock(m, v22)
						mBase = m.M
						return v51
					}
				}
			} else {
				v35 = F___pthread_mutex_unlock(m, v22)
				mBase = m.M
				return int32(0)
			}
		}
	}
}
func F_logger_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	v7 = l0 + int32(700)
	v8 = F___pthread_mutex_lock(m, v7)
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4)))
	if v9 == int32(0) {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
		if v31 != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			if base.Ui32(v33+l2) <= base.Ui32(v32) {
				if l2 == int32(0) {
					v51 = l2
				} else {
					if l2 != 0 {
						base.MemoryCopy(m, v33, l1, l2)
					} else {
					}
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v39 + l2
					v51 = l2
				}
				v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
				v56 = F___pthread_mutex_unlock(m, v7)
				mBase = m.M
				return v51
			} else {
				v45 = F__my_b_write(m, l0+int32(8), l1, l2)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 != 0 {
						v51 = int32(0)
					} else {
						v51 = l2
					}
					v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
					v56 = F___pthread_mutex_unlock(m, v7)
					mBase = m.M
					return v51
				}
			}
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v49 = F_my_write(m, v47, l1, l2, int32(0))
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				v51 = v49
				v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
				v56 = F___pthread_mutex_unlock(m, v7)
				mBase = m.M
				return v51
			}
		}
	} else {
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 8)))
		if base.Ui64(v12) < base.Ui64(v13) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
			if v31 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				if base.Ui32(v33+l2) <= base.Ui32(v32) {
					if l2 == int32(0) {
						v51 = l2
					} else {
						if l2 != 0 {
							base.MemoryCopy(m, v33, l1, l2)
						} else {
						}
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v39 + l2
						v51 = l2
					}
					v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
					v56 = F___pthread_mutex_unlock(m, v7)
					mBase = m.M
					return v51
				} else {
					v45 = F__my_b_write(m, l0+int32(8), l1, l2)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v51 = int32(0)
						} else {
							v51 = l2
						}
						v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
						v56 = F___pthread_mutex_unlock(m, v7)
						mBase = m.M
						return v51
					}
				}
			} else {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v49 = F_my_write(m, v47, l1, l2, int32(0))
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v51 = v49
					v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
					v56 = F___pthread_mutex_unlock(m, v7)
					mBase = m.M
					return v51
				}
			}
		} else {
			v15 = F_do_rotate(m, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				if v15 == int32(0) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 4)))
					if v31 != 0 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						if base.Ui32(v33+l2) <= base.Ui32(v32) {
							if l2 == int32(0) {
								v51 = l2
							} else {
								if l2 != 0 {
									base.MemoryCopy(m, v33, l1, l2)
								} else {
								}
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v39 + l2
								v51 = l2
							}
							v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
							v56 = F___pthread_mutex_unlock(m, v7)
							mBase = m.M
							return v51
						} else {
							v45 = F__my_b_write(m, l0+int32(8), l1, l2)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								if v45 != 0 {
									v51 = int32(0)
								} else {
									v51 = l2
								}
								v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
								v56 = F___pthread_mutex_unlock(m, v7)
								mBase = m.M
								return v51
							}
						}
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v49 = F_my_write(m, v47, l1, l2, int32(0))
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							v51 = v49
							v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 8))) = v52 + base.I64_extend_i32_s(v51)
							v56 = F___pthread_mutex_unlock(m, v7)
							mBase = m.M
							return v51
						}
					}
				} else {
					v21 = m.G1
					v22 = m.G1
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(368))), 0, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v26
					v28 = F___pthread_mutex_unlock(m, v7)
					mBase = m.M
					return int32(-1)
				}
			}
		}
	}
}
