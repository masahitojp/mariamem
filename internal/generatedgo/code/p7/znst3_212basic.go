package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__212basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEE7reserveEm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v96 int64
	_ = v96
	var v98 int32
	_ = v98
	var v109 int32
	_ = v109
	var v131 int32
	_ = v131
	if base.Ui32(l1) < base.Ui32(int32(2147483640)) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if int32(0) <= v18 {
			v21 = int32(10)
		} else {
			v21 = v13&int32(2147483647) - int32(1)
		}
		if base.Ui32(v21) < base.Ui32(l1) {
			v23 = m.G0
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v30 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v32 = base.B2i32(v30 < int32(0))
			if v30 < int32(0) {
				v33 = v24&int32(2147483647) - int32(1)
			} else {
				v33 = int32(10)
			}
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v35 = int32(10)
			if base.Ui32(l1) <= base.Ui32(v35) {
				v40 = v35
			} else {
				v40 = l1 | int32(7)
			}
			if base.Ui32(v40) <= base.Ui32(int32(10)) {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v71 = l0
				v72 = v43
				v73 = int32(1)
				if v24 < int32(0) {
					v78 = v34
				} else {
					v78 = int32(base.Ui32(v24) >> (uint(int32(24)) % 32))
				}
				v80 = v78 + int32(1)
				if v80 == int32(0) {
				} else {
					if v80 == int32(0) {
					} else {
						base.MemoryCopy(m, v71, v72, v80)
					}
				}
				if v73 != 0 {
					if v72 == int32(0) {
					} else {
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v89 == int32(0) {
						} else {
							v93 = F_malloc_usable_size(m, v72)
							mBase = m.M
							v96 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v93))
						}
					}
					F_dlfree(m, v72)
					mBase = m.M
				} else {
				}
				if v30 < int32(0) {
					v98 = v34
				} else {
					v98 = v30
				}
				if base.Ui32(int32(11)) <= base.Ui32(v40) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40 + int32(1) | int32(-2147483648)
				} else {
					v109 = v98 & int32(127)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v109)
				}
				return
			} else {
				v46 = v40 + int32(1)
				if base.Ui32(v33) < base.Ui32(v40) {
					v48 = F__Znwm(m, v46)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						v64 = v48
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v24 < int32(0) {
							v68 = v65
						} else {
							v68 = l0
						}
						v71 = v64
						v72 = v68
						v73 = int32(base.Ui32(v24) >> (uint(int32(31)) % 32))
						if v24 < int32(0) {
							v78 = v34
						} else {
							v78 = int32(base.Ui32(v24) >> (uint(int32(24)) % 32))
						}
						v80 = v78 + int32(1)
						if v80 == int32(0) {
						} else {
							if v80 == int32(0) {
							} else {
								base.MemoryCopy(m, v71, v72, v80)
							}
						}
						if v73 != 0 {
							if v72 == int32(0) {
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v89 == int32(0) {
								} else {
									v93 = F_malloc_usable_size(m, v72)
									mBase = m.M
									v96 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v93))
								}
							}
							F_dlfree(m, v72)
							mBase = m.M
						} else {
						}
						if v30 < int32(0) {
							v98 = v34
						} else {
							v98 = v30
						}
						if base.Ui32(int32(11)) <= base.Ui32(v40) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40 + int32(1) | int32(-2147483648)
						} else {
							v109 = v98 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v109)
						}
						return
					}
				} else {
					v50 = F__Znwm(m, v46)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						v52 = int32(m.ExcTag)
						v53 = int64(m.ExcVals[0])
						m.ExcPending = 0
						if v52 == int32(1) {
							m.G0 = v23
							v59 = F___cxa_begin_catch(m, int32(v53))
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return
							} else {
								F___cxa_end_catch(m)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return
								} else {
									return
								}
							}
						} else {
							m.ExcPending = 1
							return
						}
					} else {
						v64 = v50
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						if v24 < int32(0) {
							v68 = v65
						} else {
							v68 = l0
						}
						v71 = v64
						v72 = v68
						v73 = int32(base.Ui32(v24) >> (uint(int32(31)) % 32))
						if v24 < int32(0) {
							v78 = v34
						} else {
							v78 = int32(base.Ui32(v24) >> (uint(int32(24)) % 32))
						}
						v80 = v78 + int32(1)
						if v80 == int32(0) {
						} else {
							if v80 == int32(0) {
							} else {
								base.MemoryCopy(m, v71, v72, v80)
							}
						}
						if v73 != 0 {
							if v72 == int32(0) {
							} else {
								v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v89 == int32(0) {
								} else {
									v93 = F_malloc_usable_size(m, v72)
									mBase = m.M
									v96 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v93))
								}
							}
							F_dlfree(m, v72)
							mBase = m.M
						} else {
						}
						if v30 < int32(0) {
							v98 = v34
						} else {
							v98 = v30
						}
						if base.Ui32(int32(11)) <= base.Ui32(v40) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v98
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v40 + int32(1) | int32(-2147483648)
						} else {
							v109 = v98 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v109)
						}
						return
					}
				}
			}
		} else {
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v131 = m.ExcPending
		if v131 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE16__assign_trivialB8ne200100IPwS7_EEvT_T0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	v10 = int32(1)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v16 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if int32(0) <= v16 {
		v19 = v10
	} else {
		v19 = v11&int32(2147483647) - v10
	}
	if base.Ui32(l3) <= base.Ui32(v19) {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v11 < int32(0) {
			v24 = v21
		} else {
			v24 = l0
		}
		v72 = v24
		if l1 != l2 {
			v77 = l1
			v80 = v72
			for {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v85
				v87 = int32(4)
				v88 = v80 + v87
				v90 = v77 + v87
				if v90 != l2 {
					v77 = v90
					v80 = v88
					continue
				} else {
					break
				}
				break
			}
			v96 = v88
		} else {
			v96 = v72
		}
		v101 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v101
		v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
		if v103 < v101 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
			return
		} else {
			v108 = l3 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
			return
		}
	} else {
		v25 = int32(1073741815)
		if base.Ui32(v25-v19) < base.Ui32(l3-v19) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v111 = m.ExcPending
			if v111 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(v19) <= base.Ui32(int32(536870898)) {
				v34 = v19 << (uint(int32(1)) % 32)
				if base.Ui32(v34) < base.Ui32(l3) {
					v36 = l3
				} else {
					v36 = v34
				}
				v37 = int32(1)
				v40 = v36 | v37 + v37
				if base.Ui32(int32(1073741824)) <= base.Ui32(v40) {
					F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
					mBase = m.M
					v113 = m.ExcPending
					if v113 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v44 = v40
					v47 = F__Znwm(m, v44<<(uint(int32(2))%32))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return
					} else {
						if v19 != int32(1) {
							if v16 < int32(0) {
								v53 = v30
							} else {
								v53 = l0
							}
							if v53 == int32(0) {
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v57 == int32(0) {
								} else {
									v61 = F_malloc_usable_size(m, v53)
									mBase = m.M
									v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
								}
							}
							F_dlfree(m, v53)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v47
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 | int32(-2147483648)
						v72 = v47
						if l1 != l2 {
							v77 = l1
							v80 = v72
							for {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v85
								v87 = int32(4)
								v88 = v80 + v87
								v90 = v77 + v87
								if v90 != l2 {
									v77 = v90
									v80 = v88
									continue
								} else {
									break
								}
								break
							}
							v96 = v88
						} else {
							v96 = v72
						}
						v101 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v101
						v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						if v103 < v101 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
							return
						} else {
							v108 = l3 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
							return
						}
					}
				}
			} else {
				v44 = v25
				v47 = F__Znwm(m, v44<<(uint(int32(2))%32))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return
				} else {
					if v19 != int32(1) {
						if v16 < int32(0) {
							v53 = v30
						} else {
							v53 = l0
						}
						if v53 == int32(0) {
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v57 == int32(0) {
							} else {
								v61 = F_malloc_usable_size(m, v53)
								mBase = m.M
								v64 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v61))
							}
						}
						F_dlfree(m, v53)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v44 | int32(-2147483648)
					v72 = v47
					if l1 != l2 {
						v77 = l1
						v80 = v72
						for {
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v85
							v87 = int32(4)
							v88 = v80 + v87
							v90 = v77 + v87
							if v90 != l2 {
								v77 = v90
								v80 = v88
								continue
							} else {
								break
							}
							break
						}
						v96 = v88
					} else {
						v96 = v72
					}
					v101 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v101
					v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					if v103 < v101 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
						return
					} else {
						v108 = l3 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v108)
						return
					}
				}
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6__initEPKwm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	v3 = l2
	if base.Ui32(v3) < base.Ui32(int32(1073741816)) {
		if base.Ui32(int32(2)) <= base.Ui32(v3) {
			v11 = v3 | int32(1)
			v16 = F__Znwm(m, v11<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v11 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
				v26 = v16
				v30 = v3 << (uint(int32(2)) % 32)
				if v30 == int32(0) {
					v34 = v26
				} else {
					base.MemoryCopy(m, v26, l1, v30)
					v34 = v26
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v3<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v3)
			if v3 == int32(0) {
				v34 = l0
			} else {
				v26 = l0
				v30 = v3 << (uint(int32(2)) % 32)
				if v30 == int32(0) {
					v34 = v26
				} else {
					base.MemoryCopy(m, v26, l1, v30)
					v34 = v26
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v3<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6__initEmw(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v99 int32
	_ = v99
	v2 = l1
	if base.Ui32(v2) < base.Ui32(int32(1073741816)) {
		if base.Ui32(int32(2)) <= base.Ui32(v2) {
			v12 = v2 | int32(1)
			v17 = F__Znwm(m, v12<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v12 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v2
				v27 = v17
				v31 = v2 & int32(7)
				if v31 != 0 {
					v37 = v27
					v38 = v31
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = l2
						v42 = v37 + int32(4)
						v44 = v38 - int32(1)
						if v44 != 0 {
							v37 = v42
							v38 = v44
							continue
						} else {
							break
						}
						break
					}
					v48 = v42
					v50 = v2 & int32(-8)
				} else {
					v48 = v27
					v50 = v2
				}
				if base.Ui32(v2-int32(1)) < base.Ui32(int32(7)) {
					v87 = v27
				} else {
					v58 = v48
					v60 = v50
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(28))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(24))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(20))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(16))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(12))), 0, 4))) = l2
						v77 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v77)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(4))), 0, 4))) = l2
						v86 = v60 - v77
						if v86 != 0 {
							v58 = v58 + int32(32)
							v60 = v86
							continue
						} else {
							break
						}
						break
					}
					v87 = v27
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
				return
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v2)
			if v2 == int32(0) {
				v87 = l0
			} else {
				v27 = l0
				v31 = v2 & int32(7)
				if v31 != 0 {
					v37 = v27
					v38 = v31
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = l2
						v42 = v37 + int32(4)
						v44 = v38 - int32(1)
						if v44 != 0 {
							v37 = v42
							v38 = v44
							continue
						} else {
							break
						}
						break
					}
					v48 = v42
					v50 = v2 & int32(-8)
				} else {
					v48 = v27
					v50 = v2
				}
				if base.Ui32(v2-int32(1)) < base.Ui32(int32(7)) {
					v87 = v27
				} else {
					v58 = v48
					v60 = v50
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(28))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(24))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(20))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(16))), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(12))), 0, 4))) = l2
						v77 = int32(8)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v77)), 0, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(4))), 0, 4))) = l2
						v86 = v60 - v77
						if v86 != 0 {
							v58 = v58 + int32(32)
							v60 = v86
							continue
						} else {
							break
						}
						break
					}
					v87 = v27
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v2<<(uint(int32(2))%32))), 0, 4))) = int32(0)
			return
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v99 = m.ExcPending
		if v99 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE6assignEmw(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int64
	_ = v60
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	v9 = int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v15 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if int32(0) <= v15 {
		v18 = v9
	} else {
		v18 = v10&int32(2147483647) - v9
	}
	if base.Ui32(v18) < base.Ui32(l1) {
		v20 = int32(1073741815)
		if base.Ui32(v20-v18) < base.Ui32(l1-v18) {
			F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v75 = m.ExcPending
			if v75 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			if base.Ui32(v18) <= base.Ui32(int32(536870898)) {
				v29 = v18 << (uint(int32(1)) % 32)
				if base.Ui32(v29) < base.Ui32(l1) {
					v31 = l1
				} else {
					v31 = v29
				}
				v32 = int32(1)
				v35 = v31 | v32 + v32
				if base.Ui32(int32(1073741824)) <= base.Ui32(v35) {
					F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v38 = v35
					v41 = F__Znwm(m, v38<<(uint(int32(2))%32))
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						if v18 != int32(1) {
							if v15 < int32(0) {
								v49 = v25
							} else {
								v49 = l0
							}
							if v49 == int32(0) {
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v53 == int32(0) {
								} else {
									v57 = F_malloc_usable_size(m, v49)
									mBase = m.M
									v60 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v57))
								}
							}
							F_dlfree(m, v49)
							mBase = m.M
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 | int32(-2147483648)
						v79 = v41
						v84 = l1 & int32(7)
						if v84 != 0 {
							v90 = v79
							v91 = v84
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = l2
								v97 = v90 + int32(4)
								v99 = v91 - int32(1)
								if v99 != 0 {
									v90 = v97
									v91 = v99
									continue
								} else {
									break
								}
								break
							}
							v103 = v97
							v105 = l1 & int32(-8)
						} else {
							v103 = v79
							v105 = l1
						}
						if base.Ui32(int32(7)) <= base.Ui32(l1-int32(1)) {
							v113 = v103
							v115 = v105
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(28))), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(24))), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(20))), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(16))), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(12))), 0, 4))) = l2
								v134 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v134)), 0, 4))) = l2
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(4))), 0, 4))) = l2
								v143 = v115 - v134
								if v143 != 0 {
									v113 = v113 + int32(32)
									v115 = v143
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
						v159 = v79
						v161 = v152
						if base.I32_extend8_s(v161) < int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
						} else {
							v167 = l1 & int32(127)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v167)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
						return l0
					}
				}
			} else {
				v38 = v20
				v41 = F__Znwm(m, v38<<(uint(int32(2))%32))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v18 != int32(1) {
						if v15 < int32(0) {
							v49 = v25
						} else {
							v49 = l0
						}
						if v49 == int32(0) {
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v53 == int32(0) {
							} else {
								v57 = F_malloc_usable_size(m, v49)
								mBase = m.M
								v60 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v57))
							}
						}
						F_dlfree(m, v49)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 | int32(-2147483648)
					v79 = v41
					v84 = l1 & int32(7)
					if v84 != 0 {
						v90 = v79
						v91 = v84
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = l2
							v97 = v90 + int32(4)
							v99 = v91 - int32(1)
							if v99 != 0 {
								v90 = v97
								v91 = v99
								continue
							} else {
								break
							}
							break
						}
						v103 = v97
						v105 = l1 & int32(-8)
					} else {
						v103 = v79
						v105 = l1
					}
					if base.Ui32(int32(7)) <= base.Ui32(l1-int32(1)) {
						v113 = v103
						v115 = v105
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(28))), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(24))), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(20))), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(16))), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(12))), 0, 4))) = l2
							v134 = int32(8)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v134)), 0, 4))) = l2
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(4))), 0, 4))) = l2
							v143 = v115 - v134
							if v143 != 0 {
								v113 = v113 + int32(32)
								v115 = v143
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
					v159 = v79
					v161 = v152
					if base.I32_extend8_s(v161) < int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
					} else {
						v167 = l1 & int32(127)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v167)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
					return l0
				}
			}
		}
	} else {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v10 < int32(0) {
			v71 = v68
		} else {
			v71 = l0
		}
		if l1 != 0 {
			v79 = v71
			v84 = l1 & int32(7)
			if v84 != 0 {
				v90 = v79
				v91 = v84
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = l2
					v97 = v90 + int32(4)
					v99 = v91 - int32(1)
					if v99 != 0 {
						v90 = v97
						v91 = v99
						continue
					} else {
						break
					}
					break
				}
				v103 = v97
				v105 = l1 & int32(-8)
			} else {
				v103 = v79
				v105 = l1
			}
			if base.Ui32(int32(7)) <= base.Ui32(l1-int32(1)) {
				v113 = v103
				v115 = v105
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(28))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(24))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(20))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(16))), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(12))), 0, 4))) = l2
					v134 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+v134)), 0, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(4))), 0, 4))) = l2
					v143 = v115 - v134
					if v143 != 0 {
						v113 = v113 + int32(32)
						v115 = v143
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
			v159 = v79
			v161 = v152
		} else {
			v159 = v71
			v161 = int32(base.Ui32(v10) >> (uint(int32(24)) % 32))
		}
		if base.I32_extend8_s(v161) < int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
		} else {
			v167 = l1 & int32(127)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v167)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+l1<<(uint(int32(2))%32))), 0, 4))) = int32(0)
		return l0
	}
}
