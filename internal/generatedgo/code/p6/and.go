package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_unlock_lock_and_free_resource(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
	if v6 == int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		if v9 == int32(0) {
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v61 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(1)
				v121 = l1 + int32(72)
				v122 = F___pthread_mutex_lock(m, v121)
				mBase = m.M
				v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
				if v123 < int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v123 & int32(2147483647)
					v139 = l1 + int32(24)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
					if v141 == int32(0) {
						v145 = F___private_cond_signal(m, v139, int32(-1))
						mBase = m.M
					} else {
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
						if v146 != 0 {
							v148 = l1 + int32(32)
							for {
								v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
								v155 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v151, v151+int32(1))
								if v151 != v155 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v148, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				} else {
					v132 = (v123 - int32(1)) & int32(65535)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v132 | v123&int32(2147418112)
					if v132 != 0 {
					} else {
						v139 = l1 + int32(24)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
						if v141 == int32(0) {
							v145 = F___private_cond_signal(m, v139, int32(-1))
							mBase = m.M
						} else {
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
							if v146 != 0 {
								v148 = l1 + int32(32)
								for {
									v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
									v155 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v151, v151+int32(1))
									if v151 != v155 {
										continue
									} else {
										break
									}
									break
								}
								F___wasilibc_futex_wake_wasix(m, v148, int32(2147483647))
								mBase = m.M
							} else {
							}
						}
					}
				}
				v166 = F___pthread_mutex_unlock(m, v121)
				mBase = m.M
				v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v170 = F_lf_hash_delete(m, int32(18997708), v168, l1, int32(12))
				mBase = m.M
				v171 = m.ExcPending
				if v171 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v170 == int32(-1))
				}
			} else {
				v63 = F_lf_pinbox_get_pins(m, int32(18997728))
				mBase = m.M
				v66 = m.ExcPending
				if v66 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v63
					if v63 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = int32(1)
						v121 = l1 + int32(72)
						v122 = F___pthread_mutex_lock(m, v121)
						mBase = m.M
						v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
						if v123 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v123 & int32(2147483647)
							v139 = l1 + int32(24)
							v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
							if v141 == int32(0) {
								v145 = F___private_cond_signal(m, v139, int32(-1))
								mBase = m.M
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
								if v146 != 0 {
									v148 = l1 + int32(32)
									for {
										v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
										v155 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v151, v151+int32(1))
										if v151 != v155 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v148, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v132 = (v123 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v132 | v123&int32(2147418112)
							if v132 != 0 {
							} else {
								v139 = l1 + int32(24)
								v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
								if v141 == int32(0) {
									v145 = F___private_cond_signal(m, v139, int32(-1))
									mBase = m.M
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 12, 4)))
									if v146 != 0 {
										v148 = l1 + int32(32)
										for {
											v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
											v155 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v151, v151+int32(1))
											if v151 != v155 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v148, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v166 = F___pthread_mutex_unlock(m, v121)
						mBase = m.M
						v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v170 = F_lf_hash_delete(m, int32(18997708), v168, l1, int32(12))
						mBase = m.M
						v171 = m.ExcPending
						if v171 != 0 {
							return int32(0)
						} else {
							return base.B2i32(v170 == int32(-1))
						}
					} else {
						v69 = l1 + int32(72)
						v70 = F___pthread_mutex_lock(m, v69)
						mBase = m.M
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
						if v71 < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v71 & int32(2147483647)
							v87 = l1 + int32(24)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
							if v89 == int32(0) {
								v93 = F___private_cond_signal(m, v87, int32(-1))
								mBase = m.M
							} else {
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
								if v94 != 0 {
									v96 = l1 + int32(32)
									for {
										v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
										v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
										if v99 != v103 {
											continue
										} else {
											break
										}
										break
									}
									F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
									mBase = m.M
								} else {
								}
							}
						} else {
							v80 = (v71 - int32(1)) & int32(65535)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v80 | v71&int32(2147418112)
							if v80 != 0 {
							} else {
								v87 = l1 + int32(24)
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
								if v89 == int32(0) {
									v93 = F___private_cond_signal(m, v87, int32(-1))
									mBase = m.M
								} else {
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 12, 4)))
									if v94 != 0 {
										v96 = l1 + int32(32)
										for {
											v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
											v103 = base.AtomicRmwCmpxchg32(m, v96, int32(0), v99, v99+int32(1))
											if v99 != v103 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v96, int32(2147483647))
										mBase = m.M
									} else {
									}
								}
							}
						}
						v114 = F___pthread_mutex_unlock(m, v69)
						mBase = m.M
						return int32(1)
					}
				}
			}
		} else {
			v13 = l1 + int32(72)
			v14 = F___pthread_mutex_lock(m, v13)
			mBase = m.M
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
			if v15 < int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v15 & int32(2147483647)
				v31 = l1 + int32(24)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				if v33 == int32(0) {
					v37 = F___private_cond_signal(m, v31, int32(-1))
					mBase = m.M
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
					if v38 != 0 {
						v40 = l1 + int32(32)
						for {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							v47 = base.AtomicRmwCmpxchg32(m, v40, int32(0), v43, v43+int32(1))
							if v43 != v47 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v40, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
				v24 = (v15 - int32(1)) & int32(65535)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v24 | v15&int32(2147418112)
				if v24 != 0 {
				} else {
					v31 = l1 + int32(24)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					if v33 == int32(0) {
						v37 = F___private_cond_signal(m, v31, int32(-1))
						mBase = m.M
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
						if v38 != 0 {
							v40 = l1 + int32(32)
							for {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
								v47 = base.AtomicRmwCmpxchg32(m, v40, int32(0), v43, v43+int32(1))
								if v43 != v47 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v40, int32(2147483647))
							mBase = m.M
						} else {
						}
					}
				}
			}
			v58 = F___pthread_mutex_unlock(m, v13)
			mBase = m.M
			return int32(0)
		}
	} else {
		v13 = l1 + int32(72)
		v14 = F___pthread_mutex_lock(m, v13)
		mBase = m.M
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
		if v15 < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v15 & int32(2147483647)
			v31 = l1 + int32(24)
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			if v33 == int32(0) {
				v37 = F___private_cond_signal(m, v31, int32(-1))
				mBase = m.M
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
				if v38 != 0 {
					v40 = l1 + int32(32)
					for {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v47 = base.AtomicRmwCmpxchg32(m, v40, int32(0), v43, v43+int32(1))
						if v43 != v47 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v40, int32(2147483647))
					mBase = m.M
				} else {
				}
			}
		} else {
			v24 = (v15 - int32(1)) & int32(65535)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v24 | v15&int32(2147418112)
			if v24 != 0 {
			} else {
				v31 = l1 + int32(24)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
				if v33 == int32(0) {
					v37 = F___private_cond_signal(m, v31, int32(-1))
					mBase = m.M
				} else {
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
					if v38 != 0 {
						v40 = l1 + int32(32)
						for {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
							v47 = base.AtomicRmwCmpxchg32(m, v40, int32(0), v43, v43+int32(1))
							if v43 != v47 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v40, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			}
		}
		v58 = F___pthread_mutex_unlock(m, v13)
		mBase = m.M
		return int32(0)
	}
}
