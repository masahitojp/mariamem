package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Sp_caches15sp_caches_clearEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int64
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int64
	_ = v93
	v4 = m.G0
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v5 != 0 {
		F_my_hash_free(m, v5)
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v5 == int32(0) {
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v17 == int32(0) {
				} else {
					v21 = F_malloc_usable_size(m, v5)
					mBase = m.M
					v24 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v21))
				}
			}
			F_dlfree(m, v5)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v28 != 0 {
				F_my_hash_free(m, v28)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v28 == int32(0) {
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v40 == int32(0) {
						} else {
							v44 = F_malloc_usable_size(m, v28)
							mBase = m.M
							v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
						}
					}
					F_dlfree(m, v28)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v51 != 0 {
						F_my_hash_free(m, v51)
						mBase = m.M
						v53 = m.ExcPending
						if v53 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v51 == int32(0) {
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v63 == int32(0) {
								} else {
									v67 = F_malloc_usable_size(m, v51)
									mBase = m.M
									v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
								}
							}
							F_dlfree(m, v51)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
							v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							if v74 != 0 {
								F_my_hash_free(m, v74)
								mBase = m.M
								v76 = m.ExcPending
								if v76 != 0 {
									m.ExcPending = 0
									m.G0 = v4
									F__ZSt9terminatev(m)
									mBase = m.M
									v82 = m.ExcPending
									if v82 != 0 {
										return
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									if v74 == int32(0) {
									} else {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v86 == int32(0) {
										} else {
											v90 = F_malloc_usable_size(m, v74)
											mBase = m.M
											v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
										}
									}
									F_dlfree(m, v74)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
									return
								}
							} else {
								return
							}
						}
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v74 != 0 {
							F_my_hash_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v74 == int32(0) {
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v86 == int32(0) {
									} else {
										v90 = F_malloc_usable_size(m, v74)
										mBase = m.M
										v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
									}
								}
								F_dlfree(m, v74)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
								return
							}
						} else {
							return
						}
					}
				}
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v51 != 0 {
					F_my_hash_free(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v51 == int32(0) {
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v63 == int32(0) {
							} else {
								v67 = F_malloc_usable_size(m, v51)
								mBase = m.M
								v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
							}
						}
						F_dlfree(m, v51)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v74 != 0 {
							F_my_hash_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v74 == int32(0) {
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v86 == int32(0) {
									} else {
										v90 = F_malloc_usable_size(m, v74)
										mBase = m.M
										v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
									}
								}
								F_dlfree(m, v74)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
								return
							}
						} else {
							return
						}
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v74 != 0 {
						F_my_hash_free(m, v74)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v74 == int32(0) {
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v86 == int32(0) {
								} else {
									v90 = F_malloc_usable_size(m, v74)
									mBase = m.M
									v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
								}
							}
							F_dlfree(m, v74)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
							return
						}
					} else {
						return
					}
				}
			}
		}
	} else {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v28 != 0 {
			F_my_hash_free(m, v28)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v28 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v40 == int32(0) {
					} else {
						v44 = F_malloc_usable_size(m, v28)
						mBase = m.M
						v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
					}
				}
				F_dlfree(m, v28)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				if v51 != 0 {
					F_my_hash_free(m, v51)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v51 == int32(0) {
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v63 == int32(0) {
							} else {
								v67 = F_malloc_usable_size(m, v51)
								mBase = m.M
								v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
							}
						}
						F_dlfree(m, v51)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						if v74 != 0 {
							F_my_hash_free(m, v74)
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v4
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v74 == int32(0) {
								} else {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v86 == int32(0) {
									} else {
										v90 = F_malloc_usable_size(m, v74)
										mBase = m.M
										v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
									}
								}
								F_dlfree(m, v74)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
								return
							}
						} else {
							return
						}
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v74 != 0 {
						F_my_hash_free(m, v74)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v74 == int32(0) {
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v86 == int32(0) {
								} else {
									v90 = F_malloc_usable_size(m, v74)
									mBase = m.M
									v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
								}
							}
							F_dlfree(m, v74)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
							return
						}
					} else {
						return
					}
				}
			}
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v51 != 0 {
				F_my_hash_free(m, v51)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v51 == int32(0) {
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v63 == int32(0) {
						} else {
							v67 = F_malloc_usable_size(m, v51)
							mBase = m.M
							v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
						}
					}
					F_dlfree(m, v51)
					mBase = m.M
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					if v74 != 0 {
						F_my_hash_free(m, v74)
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v74 == int32(0) {
							} else {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v86 == int32(0) {
								} else {
									v90 = F_malloc_usable_size(m, v74)
									mBase = m.M
									v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
								}
							}
							F_dlfree(m, v74)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
							return
						}
					} else {
						return
					}
				}
			} else {
				v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				if v74 != 0 {
					F_my_hash_free(m, v74)
					mBase = m.M
					v76 = m.ExcPending
					if v76 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						if v74 == int32(0) {
						} else {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v86 == int32(0) {
							} else {
								v90 = F_malloc_usable_size(m, v74)
								mBase = m.M
								v93 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v90))
							}
						}
						F_dlfree(m, v74)
						mBase = m.M
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
						return
					}
				} else {
					return
				}
			}
		}
	}
}
