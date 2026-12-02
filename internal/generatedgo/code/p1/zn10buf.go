package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10buf_page_t9read_waitEP5trx_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	v5 = m.G0
	if l1 != 0 {
		F_tpool_wait_begin(m)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
			F_thd_wait_begin(m, v8, int32(2))
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				m.ExcPending = 0
				m.G0 = v5
				F__ZSt9terminatev(m)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1468, 4)))
				if v12 != 0 {
					v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v13 + int64(1)
				} else {
				}
				F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv(m, l0+int32(32))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					m.ExcPending = 0
					m.G0 = v5
					F__ZSt9terminatev(m)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					F_tpool_wait_end(m)
					mBase = m.M
					v22 = m.ExcPending
					if v22 != 0 {
						m.ExcPending = 0
						m.G0 = v5
						F__ZSt9terminatev(m)
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1464, 4)))
						F_thd_wait_end(m, v23)
						mBase = m.M
						v25 = m.ExcPending
						if v25 != 0 {
							m.ExcPending = 0
							m.G0 = v5
							F__ZSt9terminatev(m)
							mBase = m.M
							v32 = m.ExcPending
							if v32 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		F__ZN14ssux_lock_implILb1EE14rd_lock_nospinEv(m, l0+int32(32))
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZN10buf_pool_t15corrupted_evictEP10buf_page_tj(m *base.Module, l0 int32, l1 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	v9 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v22 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v23 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v12), v22)
	v25 = base.I32_div_u_s(v23, int32(15))
	v27 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v28 = int32(2)
	v35 = v11 + v23<<(uint(v28)%32) + v25<<(uint(v28)%32) + int32(4)
	v37 = v35 & int32(-64)
	v38 = int32(0)
	v41 = base.AtomicRmwCmpxchg32(m, v37, v38, v38, int32(-2147483648))
	if v41 != 0 {
		F__ZN15page_hash_latch15write_lock_waitEv(m, v37)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v121 = m.ExcPending
			if v121 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
			v47 = l1 - int32(3)
			v49 = base.AtomicRmwSub32(m, l0, int32(180), v47)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v52 = v50 - int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v52
			v55 = l0 + int32(32)
			if v52 != 0 {
				v72 = v49 - v47
				for {
					__spinGuard++
					if __spinGuard&16383 == 0 {
						base.SpinRelax()
					}
					if v72 != int32(3) {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					} else {
					}
					v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
					if v81 != 0 {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					} else {
					}
					v82 = int32(0)
					v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
					if v83 == v82 {
						break
					} else {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					}
					break
				}
				v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v100 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
						F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v107 = F___pthread_mutex_unlock(m, int32(18740096))
							mBase = m.M
							return
						}
					} else {
						v107 = F___pthread_mutex_unlock(m, int32(18740096))
						mBase = m.M
						return
					}
				}
			} else {
				v56 = int32(0)
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v56))
				atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4))), uint32(v56))
				v62 = int32(3)
				v64 = base.AtomicRmwSub32(m, l0, int32(32), v62)
				if v64 == v62 {
					v72 = v49 - v47
					for {
						__spinGuard++
						if __spinGuard&16383 == 0 {
							base.SpinRelax()
						}
						if v72 != int32(3) {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						} else {
						}
						v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
						if v81 != 0 {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						} else {
						}
						v82 = int32(0)
						v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
						if v83 == v82 {
							break
						} else {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						}
						break
					}
					v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v100 != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
							F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v107 = F___pthread_mutex_unlock(m, int32(18740096))
								mBase = m.M
								return
							}
						} else {
							v107 = F___pthread_mutex_unlock(m, int32(18740096))
							mBase = m.M
							return
						}
					}
				} else {
					F__ZN14srw_mutex_implILb1EE4wakeEv(m, v55)
					mBase = m.M
					v68 = m.ExcPending
					if v68 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v72 = v49 - v47
						for {
							__spinGuard++
							if __spinGuard&16383 == 0 {
								base.SpinRelax()
							}
							if v72 != int32(3) {
								v89 = int32(-200)
								for {
									v96 = v89 + int32(1)
									if v96 != 0 {
										v89 = v96
										continue
									} else {
										break
									}
									break
								}
								v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
								v72 = v98
								continue
							} else {
							}
							v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
							if v81 != 0 {
								v89 = int32(-200)
								for {
									v96 = v89 + int32(1)
									if v96 != 0 {
										v89 = v96
										continue
									} else {
										break
									}
									break
								}
								v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
								v72 = v98
								continue
							} else {
							}
							v82 = int32(0)
							v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
							if v83 == v82 {
								break
							} else {
								v89 = int32(-200)
								for {
									v96 = v89 + int32(1)
									if v96 != 0 {
										v89 = v96
										continue
									} else {
										break
									}
									break
								}
								v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
								v72 = v98
								continue
							}
							break
						}
						v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v100 != 0 {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
								F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
								mBase = m.M
								v105 = m.ExcPending
								if v105 != 0 {
									m.ExcPending = 0
									m.G0 = v9
									F__ZSt9terminatev(m)
									mBase = m.M
									v121 = m.ExcPending
									if v121 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v107 = F___pthread_mutex_unlock(m, int32(18740096))
									mBase = m.M
									return
								}
							} else {
								v107 = F___pthread_mutex_unlock(m, int32(18740096))
								mBase = m.M
								return
							}
						}
					}
				}
			}
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
		v47 = l1 - int32(3)
		v49 = base.AtomicRmwSub32(m, l0, int32(180), v47)
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v52 = v50 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v52
		v55 = l0 + int32(32)
		if v52 != 0 {
			v72 = v49 - v47
			for {
				__spinGuard++
				if __spinGuard&16383 == 0 {
					base.SpinRelax()
				}
				if v72 != int32(3) {
					v89 = int32(-200)
					for {
						v96 = v89 + int32(1)
						if v96 != 0 {
							v89 = v96
							continue
						} else {
							break
						}
						break
					}
					v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
					v72 = v98
					continue
				} else {
				}
				v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
				if v81 != 0 {
					v89 = int32(-200)
					for {
						v96 = v89 + int32(1)
						if v96 != 0 {
							v89 = v96
							continue
						} else {
							break
						}
						break
					}
					v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
					v72 = v98
					continue
				} else {
				}
				v82 = int32(0)
				v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
				if v83 == v82 {
					break
				} else {
					v89 = int32(-200)
					for {
						v96 = v89 + int32(1)
						if v96 != 0 {
							v89 = v96
							continue
						} else {
							break
						}
						break
					}
					v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
					v72 = v98
					continue
				}
				break
			}
			v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
			mBase = m.M
			v101 = m.ExcPending
			if v101 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v121 = m.ExcPending
				if v121 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v100 != 0 {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
					F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
					mBase = m.M
					v105 = m.ExcPending
					if v105 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v107 = F___pthread_mutex_unlock(m, int32(18740096))
						mBase = m.M
						return
					}
				} else {
					v107 = F___pthread_mutex_unlock(m, int32(18740096))
					mBase = m.M
					return
				}
			}
		} else {
			v56 = int32(0)
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(164), 4))), uint32(v56))
			atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4))), uint32(v56))
			v62 = int32(3)
			v64 = base.AtomicRmwSub32(m, l0, int32(32), v62)
			if v64 == v62 {
				v72 = v49 - v47
				for {
					__spinGuard++
					if __spinGuard&16383 == 0 {
						base.SpinRelax()
					}
					if v72 != int32(3) {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					} else {
					}
					v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
					if v81 != 0 {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					} else {
					}
					v82 = int32(0)
					v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
					if v83 == v82 {
						break
					} else {
						v89 = int32(-200)
						for {
							v96 = v89 + int32(1)
							if v96 != 0 {
								v89 = v96
								continue
							} else {
								break
							}
							break
						}
						v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
						v72 = v98
						continue
					}
					break
				}
				v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
				mBase = m.M
				v101 = m.ExcPending
				if v101 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v100 != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
						F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
						mBase = m.M
						v105 = m.ExcPending
						if v105 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v121 = m.ExcPending
							if v121 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v107 = F___pthread_mutex_unlock(m, int32(18740096))
							mBase = m.M
							return
						}
					} else {
						v107 = F___pthread_mutex_unlock(m, int32(18740096))
						mBase = m.M
						return
					}
				}
			} else {
				F__ZN14srw_mutex_implILb1EE4wakeEv(m, v55)
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v121 = m.ExcPending
					if v121 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v72 = v49 - v47
					for {
						__spinGuard++
						if __spinGuard&16383 == 0 {
							base.SpinRelax()
						}
						if v72 != int32(3) {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						} else {
						}
						v81 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(156), 4)))))
						if v81 != 0 {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						} else {
						}
						v82 = int32(0)
						v83 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v55, int32(0), 4)))))
						if v83 == v82 {
							break
						} else {
							v89 = int32(-200)
							for {
								v96 = v89 + int32(1)
								if v96 != 0 {
									v89 = v96
									continue
								} else {
									break
								}
								break
							}
							v98 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(180), 4)))))
							v72 = v98
							continue
						}
						break
					}
					v100 = F__ZL27buf_LRU_block_remove_hashedP10buf_page_t9page_id_tRN10buf_pool_t10hash_chainEb(m, l0, v35, int32(1))
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						m.ExcPending = 0
						m.G0 = v9
						F__ZSt9terminatev(m)
						mBase = m.M
						v121 = m.ExcPending
						if v121 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v100 != 0 {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(-1)
							F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
							mBase = m.M
							v105 = m.ExcPending
							if v105 != 0 {
								m.ExcPending = 0
								m.G0 = v9
								F__ZSt9terminatev(m)
								mBase = m.M
								v121 = m.ExcPending
								if v121 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v107 = F___pthread_mutex_unlock(m, int32(18740096))
								mBase = m.M
								return
							}
						} else {
							v107 = F___pthread_mutex_unlock(m, int32(18740096))
							mBase = m.M
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN10buf_pool_t8LRU_warnEv(m *base.Module) {
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v1 = int32(0)
	base.AtomicStore32_8(m, int32(18740568), v1, v1)
	v8 = base.AtomicLoad32_8u(m, int32(18740576), v1)
	if v8 == v1 {
		v11 = m.G0
		v13 = int32(1)
		base.AtomicStore32_8(m, int32(18740576), int32(0), v13)
		F__Z17sql_print_warningPKcz(m, int32(8844433), int32(0))
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v11
			F__ZSt9terminatev(m)
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			F__ZNK10buf_pool_t16print_flush_infoEv(m)
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F__ZN10buf_pool_t8io_buf_t7reserveEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	if l0 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v99
L2:
	;
	goto L5
L3:
	;
	goto L4
L4:
	;
	goto L20
L5:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740812, 0, 4)))
	if v8 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740816, 0, 4)))
	v13 = v12
	v14 = v8 << (uint(int32(4)) % 32)
	goto L10
L8:
	;
	goto L9
L9:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v15 = int32(0)
	v16 = base.AtomicLoad32_8u(m, v13, v15)
	if v16 == v15 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v19 = int32(1)
	v20 = int32(0)
	v21 = base.AtomicRmwXchg32_8u(m, v13, v20, v19)
	if v21&v19 == v20 {
		v99 = v13
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v26 = int32(16)
	v29 = v14 - v26
	if v29 != 0 {
		v13 = v13 + v26
		v14 = v29
		goto L10
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	goto L11
L17:
	;
	return int32(0)
L18:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	goto L5
L20:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740812, 0, 4)))
	if v42 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740816, 0, 4)))
	v47 = v46
	v48 = v42 << (uint(int32(4)) % 32)
	goto L25
L23:
	;
	goto L24
L24:
	;
	F__ZN11buf_dblwr_t21flush_buffered_writesEv(m)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L17
	} else {
		goto L32
	}
L25:
	;
	v49 = int32(0)
	v50 = base.AtomicLoad32_8u(m, v47, v49)
	if v50 == v49 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v53 = int32(1)
	v54 = int32(0)
	v55 = base.AtomicRmwXchg32_8u(m, v47, v54, v53)
	if v55&v53 == v54 {
		v99 = v47
		goto L1
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v60 = int32(16)
	v63 = v48 - v60
	if v63 != 0 {
		v47 = v47 + v60
		v48 = v63
		goto L25
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	goto L26
L32:
	;
	F__Z35os_aio_wait_until_no_pending_writesb(m, int32(1))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L17
	} else {
		goto L33
	}
L33:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740812, 0, 4)))
	if v72 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740816, 0, 4)))
	v77 = v76
	v78 = v72 << (uint(int32(4)) % 32)
	goto L37
L35:
	;
	goto L36
L36:
	;
	F__Z34os_aio_wait_until_no_pending_readsb(m, int32(1))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L17
	} else {
		goto L44
	}
L37:
	;
	v79 = int32(0)
	v80 = base.AtomicLoad32_8u(m, v77, v79)
	if v80 == v79 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L36
L39:
	;
	v83 = int32(1)
	v84 = int32(0)
	v85 = base.AtomicRmwXchg32_8u(m, v77, v84, v83)
	if v85&v83 == v84 {
		v99 = v77
		goto L1
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v90 = int32(16)
	v93 = v78 - v90
	if v93 != 0 {
		v77 = v77 + v90
		v78 = v93
		goto L37
	} else {
		goto L43
	}
L42:
	;
	goto L41
L43:
	;
	goto L38
L44:
	;
	goto L20
}
