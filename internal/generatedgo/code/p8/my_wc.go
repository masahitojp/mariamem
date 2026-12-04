package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = l1
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(int32(255)) < base.Ui32(v2) {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		}
	}
}
func F_my_wc_mb_eucjpms(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v2 = l1
	v5 = int32(0)
	if v2 <= int32(127) {
		if base.Ui32(l3) <= base.Ui32(l2) {
			return int32(-101)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v2)
			return int32(1)
		}
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(v2) {
			v63 = v5
			return v63
		} else {
			v18 = v2 << (uint(int32(1)) % 32)
			v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 14895392, 2))))
			if v19 != 0 {
				if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
					return int32(-102)
				} else {
					v25 = int32(8)
					v29 = v19<<(uint(v25)%32) | int32(base.Ui32(v19)>>(uint(v25)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v29)
					return int32(2)
				}
			} else {
				v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 15026464, 2))))
				if v33 != 0 {
					if base.Ui32(l3) < base.Ui32(l2+int32(3)) {
						return int32(-103)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v33)
						v40 = int32(143)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v40)
						v43 = int32(base.Ui32(v33) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v43)
						return int32(3)
					}
				} else {
					if base.Ui32(int32(62)) < base.Ui32(v2-int32(65377)) {
						v63 = v5
						return v63
					} else {
						v51 = int32(2)
						if base.Ui32(l3) < base.Ui32(l2+v51) {
							return int32(-102)
						} else {
							v57 = int32(142)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v57)
							v60 = v2 - int32(-64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v60)
							v63 = v51
							return v63
						}
					}
				}
			}
		}
	}
}
func F_my_wc_mb_utf8mb3_escape_double_quote_and_backslash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v7 = F_my_wc_mb_utf8mb3_escape(m, l0, l1, l2, l3, int32(34), int32(92))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_wc_mb_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		if base.Ui32(l1) < base.Ui32(int32(128)) {
			v22 = int32(1)
			if base.Ui32(l3) < base.Ui32(v22+l2) {
				return int32(-100) - v22
			} else {
				switch v22 - int32(2) {
				case 0:
					v49 = l1
					v53 = v49&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
					v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
				case 1:
					v39 = l1
					v43 = v39&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
					v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
					v53 = v49&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
					v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
				case 2:
					v33 = l1&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v33)
					v39 = int32(base.Ui32(l1)>>(uint(int32(6))%32)) | int32(65536)
					v43 = v39&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
					v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
					v53 = v49&int32(63) | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
					v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
				default:
					v59 = l1
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v59)
				return v22
			}
		} else {
			if base.Ui32(l1) < base.Ui32(int32(2048)) {
				v22 = int32(2)
				if base.Ui32(l3) < base.Ui32(v22+l2) {
					return int32(-100) - v22
				} else {
					switch v22 - int32(2) {
					case 0:
						v49 = l1
						v53 = v49&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
						v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
					case 1:
						v39 = l1
						v43 = v39&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
						v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
						v53 = v49&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
						v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
					case 2:
						v33 = l1&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v33)
						v39 = int32(base.Ui32(l1)>>(uint(int32(6))%32)) | int32(65536)
						v43 = v39&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
						v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
						v53 = v49&int32(63) | int32(128)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
						v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
					default:
						v59 = l1
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v59)
					return v22
				}
			} else {
				if base.Ui32(l1) < base.Ui32(int32(65536)) {
					v22 = int32(3)
					if base.Ui32(l3) < base.Ui32(v22+l2) {
						return int32(-100) - v22
					} else {
						switch v22 - int32(2) {
						case 0:
							v49 = l1
							v53 = v49&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
							v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
						case 1:
							v39 = l1
							v43 = v39&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
							v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
							v53 = v49&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
							v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
						case 2:
							v33 = l1&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v33)
							v39 = int32(base.Ui32(l1)>>(uint(int32(6))%32)) | int32(65536)
							v43 = v39&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
							v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
							v53 = v49&int32(63) | int32(128)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
							v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
						default:
							v59 = l1
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v59)
						return v22
					}
				} else {
					if base.Ui32(int32(2097151)) < base.Ui32(l1) {
						return int32(0)
					} else {
						v22 = int32(4)
						if base.Ui32(l3) < base.Ui32(v22+l2) {
							return int32(-100) - v22
						} else {
							switch v22 - int32(2) {
							case 0:
								v49 = l1
								v53 = v49&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
								v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
							case 1:
								v39 = l1
								v43 = v39&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
								v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
								v53 = v49&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
								v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
							case 2:
								v33 = l1&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v33)
								v39 = int32(base.Ui32(l1)>>(uint(int32(6))%32)) | int32(65536)
								v43 = v39&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v43)
								v49 = int32(base.Ui32(v39)>>(uint(int32(6))%32)) | int32(2048)
								v53 = v49&int32(63) | int32(128)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v53)
								v59 = int32(base.Ui32(v49)>>(uint(int32(6))%32)) | int32(192)
							default:
								v59 = l1
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v59)
							return v22
						}
					}
				}
			}
		}
	}
}
func F_my_wc_to_printable_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	v5 = l4
	if base.Ui32(l1-int32(32)) < base.Ui32(int32(95)) {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if int32(0) < v29 {
				v128 = v29
				return v128
			} else {
				v38 = l6<<(uint(int32(2))%32) + l5
				if base.Ui32(l3) < base.Ui32(l2+v38) {
					return int32(-100) - v38
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
					if v44&int32(32) == int32(0) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
						v50 = int32(15)
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
						return int32(5)
					} else {
						v74 = int32(0)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
						v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							if v79 != l5 {
								v128 = v74
								return v128
							} else {
								v82 = int32(15)
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
								v100 = l2 + l5
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
								v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									if v103 != l6 {
										v128 = v74
										return v128
									} else {
										v106 = v100 + l6
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
										v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											if v109 != l6 {
												v128 = v74
												return v128
											} else {
												v112 = v106 + l6
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
												v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													if v115 != l6 {
														v128 = v74
														return v128
													} else {
														v118 = v112 + l6
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
														v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															return int32(0)
														} else {
															if v121 != l6 {
																v128 = v74
															} else {
																v128 = v118 + l6 - l2
															}
															return v128
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		if base.Ui32(l1) <= base.Ui32(int32(159)) {
			if base.Ui32(int32(13)) < base.Ui32(l1) {
				v38 = l6<<(uint(int32(2))%32) + l5
				if base.Ui32(l3) < base.Ui32(l2+v38) {
					return int32(-100) - v38
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
					if v44&int32(32) == int32(0) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
						v50 = int32(15)
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
						return int32(5)
					} else {
						v74 = int32(0)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
						v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							if v79 != l5 {
								v128 = v74
								return v128
							} else {
								v82 = int32(15)
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
								v100 = l2 + l5
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
								v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									if v103 != l6 {
										v128 = v74
										return v128
									} else {
										v106 = v100 + l6
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
										v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											if v109 != l6 {
												v128 = v74
												return v128
											} else {
												v112 = v106 + l6
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
												v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													if v115 != l6 {
														v128 = v74
														return v128
													} else {
														v118 = v112 + l6
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
														v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															return int32(0)
														} else {
															if v121 != l6 {
																v128 = v74
															} else {
																v128 = v118 + l6 - l2
															}
															return v128
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				if int32(1)<<(uint(l1)%32)&int32(9728) != 0 {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
					v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						if int32(0) < v29 {
							v128 = v29
							return v128
						} else {
							v38 = l6<<(uint(int32(2))%32) + l5
							if base.Ui32(l3) < base.Ui32(l2+v38) {
								return int32(-100) - v38
							} else {
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
								if v44&int32(32) == int32(0) {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
									v50 = int32(15)
									v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
									v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
									v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
									v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
									return int32(5)
								} else {
									v74 = int32(0)
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
									v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
									mBase = m.M
									v80 = m.ExcPending
									if v80 != 0 {
										return int32(0)
									} else {
										if v79 != l5 {
											v128 = v74
											return v128
										} else {
											v82 = int32(15)
											v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
											v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
											v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
											v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
											v100 = l2 + l5
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
											v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
											mBase = m.M
											v104 = m.ExcPending
											if v104 != 0 {
												return int32(0)
											} else {
												if v103 != l6 {
													v128 = v74
													return v128
												} else {
													v106 = v100 + l6
													v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
													v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
													v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
													mBase = m.M
													v110 = m.ExcPending
													if v110 != 0 {
														return int32(0)
													} else {
														if v109 != l6 {
															v128 = v74
															return v128
														} else {
															v112 = v106 + l6
															v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
															v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
															v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
															mBase = m.M
															v116 = m.ExcPending
															if v116 != 0 {
																return int32(0)
															} else {
																if v115 != l6 {
																	v128 = v74
																	return v128
																} else {
																	v118 = v112 + l6
																	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
																	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
																	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
																	mBase = m.M
																	v122 = m.ExcPending
																	if v122 != 0 {
																		return int32(0)
																	} else {
																		if v121 != l6 {
																			v128 = v74
																		} else {
																			v128 = v118 + l6 - l2
																		}
																		return v128
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				} else {
					v38 = l6<<(uint(int32(2))%32) + l5
					if base.Ui32(l3) < base.Ui32(l2+v38) {
						return int32(-100) - v38
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
						if v44&int32(32) == int32(0) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
							v50 = int32(15)
							v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
							v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
							return int32(5)
						} else {
							v74 = int32(0)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
							v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
							mBase = m.M
							v80 = m.ExcPending
							if v80 != 0 {
								return int32(0)
							} else {
								if v79 != l5 {
									v128 = v74
									return v128
								} else {
									v82 = int32(15)
									v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
									v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
									v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
									v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
									v100 = l2 + l5
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
									v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
									mBase = m.M
									v104 = m.ExcPending
									if v104 != 0 {
										return int32(0)
									} else {
										if v103 != l6 {
											v128 = v74
											return v128
										} else {
											v106 = v100 + l6
											v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
											v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
											v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
											mBase = m.M
											v110 = m.ExcPending
											if v110 != 0 {
												return int32(0)
											} else {
												if v109 != l6 {
													v128 = v74
													return v128
												} else {
													v112 = v106 + l6
													v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
													v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
													mBase = m.M
													v116 = m.ExcPending
													if v116 != 0 {
														return int32(0)
													} else {
														if v115 != l6 {
															v128 = v74
															return v128
														} else {
															v118 = v112 + l6
															v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
															v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
															v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
															mBase = m.M
															v122 = m.ExcPending
															if v122 != 0 {
																return int32(0)
															} else {
																if v121 != l6 {
																	v128 = v74
																} else {
																	v128 = v118 + l6 - l2
																}
																return v128
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			if l1&int32(-2048) == int32(55296) {
				v38 = l6<<(uint(int32(2))%32) + l5
				if base.Ui32(l3) < base.Ui32(l2+v38) {
					return int32(-100) - v38
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
					if v44&int32(32) == int32(0) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
						v50 = int32(15)
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
						v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
						v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
						return int32(5)
					} else {
						v74 = int32(0)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
						v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
						mBase = m.M
						v80 = m.ExcPending
						if v80 != 0 {
							return int32(0)
						} else {
							if v79 != l5 {
								v128 = v74
								return v128
							} else {
								v82 = int32(15)
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
								v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
								v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
								v100 = l2 + l5
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
								v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
								mBase = m.M
								v104 = m.ExcPending
								if v104 != 0 {
									return int32(0)
								} else {
									if v103 != l6 {
										v128 = v74
										return v128
									} else {
										v106 = v100 + l6
										v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
										v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
										v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
										mBase = m.M
										v110 = m.ExcPending
										if v110 != 0 {
											return int32(0)
										} else {
											if v109 != l6 {
												v128 = v74
												return v128
											} else {
												v112 = v106 + l6
												v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
												v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
												mBase = m.M
												v116 = m.ExcPending
												if v116 != 0 {
													return int32(0)
												} else {
													if v115 != l6 {
														v128 = v74
														return v128
													} else {
														v118 = v112 + l6
														v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
														v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
														mBase = m.M
														v122 = m.ExcPending
														if v122 != 0 {
															return int32(0)
														} else {
															if v121 != l6 {
																v128 = v74
															} else {
																v128 = v118 + l6 - l2
															}
															return v128
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 4)))
				v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					if int32(0) < v29 {
						v128 = v29
						return v128
					} else {
						v38 = l6<<(uint(int32(2))%32) + l5
						if base.Ui32(l3) < base.Ui32(l2+v38) {
							return int32(-100) - v38
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
							if v44&int32(32) == int32(0) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v5)
								v50 = int32(15)
								v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v50)), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v52)
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v50)), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))) = uint8(v58)
								v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v50)), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v64)
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v50)), 9692512, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v70)
								return int32(5)
							} else {
								v74 = int32(0)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 24, 4)))
								v79 = m.T0[v78].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v5&int32(255), l2, l3)
								mBase = m.M
								v80 = m.ExcPending
								if v80 != 0 {
									return int32(0)
								} else {
									if v79 != l5 {
										v128 = v74
										return v128
									} else {
										v82 = int32(15)
										v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1&v82)), 9692512, 1))))
										v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(4))%32))&v82)), 9692512, 1))))
										v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(8))%32))&v82)), 9692512, 1))))
										v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(12))%32))&v82)), 9692512, 1))))
										v100 = l2 + l5
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
										v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
										v103 = m.T0[v102].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v99, v100, l3)
										mBase = m.M
										v104 = m.ExcPending
										if v104 != 0 {
											return int32(0)
										} else {
											if v103 != l6 {
												v128 = v74
												return v128
											} else {
												v106 = v100 + l6
												v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
												v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 24, 4)))
												v109 = m.T0[v108].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v94, v106, l3)
												mBase = m.M
												v110 = m.ExcPending
												if v110 != 0 {
													return int32(0)
												} else {
													if v109 != l6 {
														v128 = v74
														return v128
													} else {
														v112 = v106 + l6
														v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
														v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
														v115 = m.T0[v114].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v89, v112, l3)
														mBase = m.M
														v116 = m.ExcPending
														if v116 != 0 {
															return int32(0)
														} else {
															if v115 != l6 {
																v128 = v74
																return v128
															} else {
																v118 = v112 + l6
																v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
																v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
																v121 = m.T0[v120].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v84, v118, l3)
																mBase = m.M
																v122 = m.ExcPending
																if v122 != 0 {
																	return int32(0)
																} else {
																	if v121 != l6 {
																		v128 = v74
																	} else {
																		v128 = v118 + l6 - l2
																	}
																	return v128
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_my_wc_to_printable_sjis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F_my_wc_to_printable_ex(m, l0, l1, l2, l3, int32(92), int32(2), int32(1))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
