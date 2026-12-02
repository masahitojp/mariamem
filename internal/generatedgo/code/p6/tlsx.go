package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSX_GetResponseSize(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v4)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
	switch l1 - int32(2) {
	case 0:
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
		v24 = v22 - int32(192)
		if base.Ui32(v24) <= base.Ui32(int32(16)) {
			if int32(1)<<(uint(v24)%32)&int32(69633) != 0 {
			} else {
				if v22 == int32(19) {
				} else {
					v51 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 1))) = uint8(v51)
				}
			}
		} else {
			if v22 == int32(19) {
			} else {
				v51 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 1))) = uint8(v51)
			}
		}
		v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 2))) = uint16(v53)
		v56 = v10 + int32(14)
		v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
		v58 = int32(3)
		v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 1, 1))))
		if base.B2i32(v57 == v58)&base.B2i32(base.Ui32(v58) < base.Ui32(v60)) != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(-1)
			v66 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v66)
			v68 = int32(247)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 1))) = uint8(v68)
			v72 = v68
		} else {
			v72 = int32(8)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 22, 1))) = uint8(v72)
		if l1 != int32(2) {
			v97 = v4
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			if v78&int32(16384) == int32(0) {
				v97 = v4
			} else {
				v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v83)
				v86 = v10 + int32(12)
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
				v88 = int32(3)
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 1))))
				if base.B2i32(v87 == v88)&base.B2i32(base.Ui32(v88) < base.Ui32(v90)) != 0 {
					v97 = v4
				} else {
					v94 = int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v94)
					v97 = v94
				}
			}
		}
		v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v100 == int32(3) {
			v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v104 != 0 {
				v106 = int32(1)
			} else {
				v106 = int32(0)
			}
		} else {
			v106 = int32(0)
		}
		if v106 == int32(0) {
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v109 != int32(254) {
				v120 = v97
				if l1 != int32(2) {
					v127 = v120
					v136 = v127 + int32(2)
				} else {
					v123 = int32(0)
					if v120 == v123 {
						v136 = v123
					} else {
						v127 = v120
						v136 = v127 + int32(2)
					}
				}
				v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				v138 = v136 + v137
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
				v141 = int32(0)
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
				mBase = m.M
				if v117 != 0 {
					v141 = v117
				} else {
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
					v120 = v118
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				}
			}
		} else {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
			mBase = m.M
			if v117 != 0 {
				v141 = v117
			} else {
				v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
				v120 = v118
				if l1 != int32(2) {
					v127 = v120
					v136 = v127 + int32(2)
				} else {
					v123 = int32(0)
					if v120 == v123 {
						v136 = v123
					} else {
						v127 = v120
						v136 = v127 + int32(2)
					}
				}
				v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				v138 = v136 + v137
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
				v141 = int32(0)
			}
		}
	default:
		if l1 != int32(2) {
			v97 = v4
		} else {
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			if v78&int32(16384) == int32(0) {
				v97 = v4
			} else {
				v83 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 2))) = uint16(v83)
				v86 = v10 + int32(12)
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
				v88 = int32(3)
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1, 1))))
				if base.B2i32(v87 == v88)&base.B2i32(base.Ui32(v88) < base.Ui32(v90)) != 0 {
					v97 = v4
				} else {
					v94 = int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))) = uint16(v94)
					v97 = v94
				}
			}
		}
		v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v100 == int32(3) {
			v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v104 != 0 {
				v106 = int32(1)
			} else {
				v106 = int32(0)
			}
		} else {
			v106 = int32(0)
		}
		if v106 == int32(0) {
			v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v109 != int32(254) {
				v120 = v97
				if l1 != int32(2) {
					v127 = v120
					v136 = v127 + int32(2)
				} else {
					v123 = int32(0)
					if v120 == v123 {
						v136 = v123
					} else {
						v127 = v120
						v136 = v127 + int32(2)
					}
				}
				v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				v138 = v136 + v137
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
				v141 = int32(0)
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
				mBase = m.M
				if v117 != 0 {
					v141 = v117
				} else {
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
					v120 = v118
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				}
			}
		} else {
			v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
			mBase = m.M
			if v117 != 0 {
				v141 = v117
			} else {
				v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
				v120 = v118
				if l1 != int32(2) {
					v127 = v120
					v136 = v127 + int32(2)
				} else {
					v123 = int32(0)
					if v120 == v123 {
						v136 = v123
					} else {
						v127 = v120
						v136 = v127 + int32(2)
					}
				}
				v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				v138 = v136 + v137
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
				v141 = int32(0)
			}
		}
	case 4:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(-1)
		v39 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v39)
		v41 = int32(63479)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 2))) = uint16(v41)
		if l0 == int32(0) {
			v127 = v4
			v136 = v127 + int32(2)
			v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			v138 = v136 + v137
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
			v141 = int32(0)
		} else {
			v97 = v4
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v100 == int32(3) {
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if v104 != 0 {
					v106 = int32(1)
				} else {
					v106 = int32(0)
				}
			} else {
				v106 = int32(0)
			}
			if v106 == int32(0) {
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v109 != int32(254) {
					v120 = v97
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				} else {
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
					mBase = m.M
					if v117 != 0 {
						v141 = v117
					} else {
						v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
						v120 = v118
						if l1 != int32(2) {
							v127 = v120
							v136 = v127 + int32(2)
						} else {
							v123 = int32(0)
							if v120 == v123 {
								v136 = v123
							} else {
								v127 = v120
								v136 = v127 + int32(2)
							}
						}
						v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
						v138 = v136 + v137
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
						v141 = int32(0)
					}
				}
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
				mBase = m.M
				if v117 != 0 {
					v141 = v117
				} else {
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
					v120 = v118
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				}
			}
		}
	case 6:
		v27 = int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))) = uint8(v27)
		v29 = int32(2056)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 21, 2))) = uint16(v29)
		v31 = int32(8)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 1))) = uint8(v31)
		if l0 == int32(0) {
			v127 = v4
			v136 = v127 + int32(2)
			v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			v138 = v136 + v137
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
			v141 = int32(0)
		} else {
			v97 = v4
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v100 == int32(3) {
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if v104 != 0 {
					v106 = int32(1)
				} else {
					v106 = int32(0)
				}
			} else {
				v106 = int32(0)
			}
			if v106 == int32(0) {
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v109 != int32(254) {
					v120 = v97
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				} else {
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
					mBase = m.M
					if v117 != 0 {
						v141 = v117
					} else {
						v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
						v120 = v118
						if l1 != int32(2) {
							v127 = v120
							v136 = v127 + int32(2)
						} else {
							v123 = int32(0)
							if v120 == v123 {
								v136 = v123
							} else {
								v127 = v120
								v136 = v127 + int32(2)
							}
						}
						v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
						v138 = v136 + v137
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
						v141 = int32(0)
					}
				}
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
				mBase = m.M
				if v117 != 0 {
					v141 = v117
				} else {
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
					v120 = v118
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				}
			}
		}
	case 9:
		v33 = int32(223)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 1))) = uint8(v33)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 8))) = int64(-1)
		if l0 == int32(0) {
			v127 = v4
			v136 = v127 + int32(2)
			v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			v138 = v136 + v137
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
			v141 = int32(0)
		} else {
			v97 = v4
			v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v100 == int32(3) {
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if v104 != 0 {
					v106 = int32(1)
				} else {
					v106 = int32(0)
				}
			} else {
				v106 = int32(0)
			}
			if v106 == int32(0) {
				v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v109 != int32(254) {
					v120 = v97
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				} else {
					v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
					mBase = m.M
					if v117 != 0 {
						v141 = v117
					} else {
						v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
						v120 = v118
						if l1 != int32(2) {
							v127 = v120
							v136 = v127 + int32(2)
						} else {
							v123 = int32(0)
							if v120 == v123 {
								v136 = v123
							} else {
								v127 = v120
								v136 = v127 + int32(2)
							}
						}
						v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
						v138 = v136 + v137
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
						v141 = int32(0)
					}
				}
			} else {
				v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v117 = F_TLSX_GetSize(m, v112, v10+int32(16), l1, v10+int32(30))
				mBase = m.M
				if v117 != 0 {
					v141 = v117
				} else {
					v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 30, 2))))
					v120 = v118
					if l1 != int32(2) {
						v127 = v120
						v136 = v127 + int32(2)
					} else {
						v123 = int32(0)
						if v120 == v123 {
							v136 = v123
						} else {
							v127 = v120
							v136 = v127 + int32(2)
						}
					}
					v137 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
					v138 = v136 + v137
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v138)
					v141 = int32(0)
				}
			}
		}
	}
	m.G0 = v10 + int32(32)
	return v141
}
func F_TLSX_GetSize(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v57 int32
	_ = v57
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v308 int32
	_ = v308
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	v5 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v518 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
	v519 = v518 + v508
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v519)
	m.G0 = v18 + int32(16)
	return v511
L2:
	;
	v508 = v5
	v511 = v5
	goto L1
L3:
	;
	goto L4
L4:
	;
	v23 = int32(13)
	if l2 != v23 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = int32(25)
	goto L7
L6:
	;
	v26 = v23
	goto L7
L7:
	;
	v29 = base.B2i32(l2 != int32(1))
	if l2 != int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v30 = v26
	goto L10
L9:
	;
	v30 = int32(13)
	goto L10
L10:
	;
	v36 = base.B2i32(l2&int32(251) == int32(2))
	if l2&int32(251) == int32(2) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v37 = int32(0)
	goto L13
L12:
	;
	v37 = int32(-394)
	goto L13
L13:
	;
	v39 = l2 - int32(1)
	v40 = l0
	v45 = v5
	v48 = v5
	goto L14
L14:
	;
	v57 = v40
	goto L16
L15:
	;
	v508 = v45
	v511 = v48
	goto L1
L16:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4)))
	switch v39 {
	case 0, 12:
		goto L19
	default:
		goto L20
	}
L17:
	;
	goto L15
L18:
	;
	if v70 != 0 {
		v57 = v70
		goto L16
	} else {
		goto L135
	}
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	if v75&int32(65535) == int32(65281) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 1))))
	if v71 == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v80 = int32(63)
	goto L24
L23:
	;
	v80 = v75
	goto L24
L24:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(base.Ui32(v80&int32(65528))>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v86)>>(uint(v80&int32(7))%32))&int32(1) != 0 {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v93 = v45 + int32(4)
	switch v75 - int32(10) {
	case 0:
		goto L34
	case 1:
		goto L33
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 38, 39:
		v472 = v75
		v473 = v93
		v476 = v48
		goto L26
	case 3:
		goto L32
	case 33:
		goto L30
	case 37:
		goto L28
	case 40:
		goto L29
	case 41:
		goto L31
	default:
		goto L35
	}
L26:
	;
	if v472&int32(65535) == int32(65281) {
		goto L131
	} else {
		goto L132
	}
L27:
	;
	v472 = int32(51)
	v473 = v93 + v457
	v476 = v48
	goto L26
L28:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 805, 1))))
	if v329&int32(3) == int32(0) {
		goto L98
	} else {
		goto L99
	}
L29:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+int32(952))), 0, 2))))
	v472 = int32(50)
	v473 = v45 + v323 + int32(6)
	v476 = v48
	goto L26
L30:
	;
	if v29 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L31:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v207 = int32(2)
	switch v39 {
	case 0:
		goto L64
	default:
		goto L63
	case 5:
		v457 = v207
		goto L27
	}
L32:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 2))))
	if v192 != 0 {
		goto L57
	} else {
		goto L58
	}
L33:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v151 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L34:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v111 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L35:
	;
	if v75 != int32(65281) {
		v472 = v75
		v473 = v93
		v476 = v48
		goto L26
	} else {
		goto L36
	}
L36:
	;
	v98 = int32(1)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	if v99 == int32(0) {
		v108 = v98
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v472 = int32(65281)
	v473 = v108 + v93
	v476 = v48
	goto L26
L38:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 1))))
	if v102 == int32(0) {
		v108 = v98
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 1, 1))))
	if v106 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v107 = v30
	goto L42
L41:
	;
	v107 = int32(1)
	goto L42
L42:
	;
	v108 = v107
	goto L37
L43:
	;
	v472 = int32(10)
	v473 = v136 + v93
	v476 = v48
	goto L26
L44:
	;
	v136 = int32(2)
	goto L43
L45:
	;
	goto L46
L46:
	;
	v118 = int32(2)
	v120 = v111
	goto L47
L47:
	;
	v132 = v118 + int32(2)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
	if v133 != 0 {
		v118 = v132
		v120 = v133
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v136 = v132
	goto L43
L49:
	;
	goto L48
L50:
	;
	v472 = int32(11)
	v473 = v176 + v93
	v476 = v48
	goto L26
L51:
	;
	v176 = int32(1)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v158 = int32(1)
	v160 = v151
	goto L54
L54:
	;
	v172 = v158 + int32(1)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v173 != 0 {
		v158 = v172
		v160 = v173
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v176 = v172
	goto L50
L56:
	;
	goto L55
L57:
	;
	v201 = v192
	goto L59
L58:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 4, 4)))
	if v194 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v472 = int32(13)
	v473 = v201 + v45 + int32(6)
	v476 = v48
	goto L26
L60:
	;
	v197 = v194
	goto L62
L61:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 116, 4)))
	v197 = v196
	goto L62
L62:
	;
	v198 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 2))))
	v201 = v198
	goto L59
L63:
	;
	v233 = v206
	v237 = int32(0)
	goto L69
L64:
	;
	if v206 == int32(0) {
		v457 = v207
		goto L27
	} else {
		goto L65
	}
L65:
	;
	v212 = v206
	v216 = v207
	goto L66
L66:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 24, 2))))
	v228 = v216 + v225 + int32(4)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 36, 4)))
	if v229 != 0 {
		v212 = v229
		v216 = v228
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v457 = v228
	goto L27
L68:
	;
	goto L67
L69:
	;
	if v233 == int32(0) {
		v457 = v237
		goto L27
	} else {
		goto L71
	}
L71:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 36, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 20, 4)))
	if v249 == int32(0) {
		v233 = v248
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v252 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 24, 2))))
	v233 = v248
	v237 = v237 + v252 + int32(4)
	goto L69
L73:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4)))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 829, 1))))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 804, 4)))
	v265 = v263 & int32(4194304)
	if v265 != 0 {
		goto L76
	} else {
		goto L77
	}
L74:
	;
	goto L75
L75:
	;
	if l2&int32(251) == int32(2) {
		goto L93
	} else {
		goto L94
	}
L76:
	;
	v266 = int32(252)
	goto L78
L77:
	;
	v266 = int32(4)
	goto L78
L78:
	;
	if base.Ui32(v260) <= base.Ui32(v266) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 803, 1))))
	v273 = base.B2i32(v268&int32(32) == int32(0))
	goto L81
L80:
	;
	v273 = int32(0)
	goto L81
L81:
	;
	if v263&int32(16384) == int32(0) {
		v308 = v273
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v472 = int32(43)
	v473 = v45 + v308<<(uint(int32(1))%32) + int32(5)
	v476 = int32(0)
	goto L26
L83:
	;
	if v265 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v280 = int32(253)
	goto L86
L85:
	;
	v280 = int32(3)
	goto L86
L86:
	;
	if base.Ui32(v260) <= base.Ui32(v280) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 803, 1))))
	v288 = v273 + base.B2i32(v282&int32(8) == int32(0))
	goto L89
L88:
	;
	v288 = v273
	goto L89
L89:
	;
	if base.B2i32(v265 == int32(0))&base.B2i32(base.Ui32(int32(2)) < base.Ui32(v260)) != 0 {
		v308 = v288
		goto L82
	} else {
		goto L90
	}
L90:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 800, 4)))
	v299 = v288 + base.B2i32(v294&int32(67108864) == int32(0))
	if v265 != 0 {
		v308 = v299
		goto L82
	} else {
		goto L91
	}
L91:
	;
	if base.Ui32(int32(1)) < base.Ui32(v260) {
		v308 = v299
		goto L82
	} else {
		goto L92
	}
L92:
	;
	v308 = v299 + base.B2i32(v294&int32(8192) == int32(0))
	goto L82
L93:
	;
	v318 = v45 + int32(6)
	goto L95
L94:
	;
	v318 = v93
	goto L95
L95:
	;
	v472 = int32(43)
	v473 = v318
	v476 = v37
	goto L26
L96:
	;
	v472 = v449
	v473 = v93 + v441
	v476 = v48
	goto L26
L97:
	;
	v349 = v343
	v352 = int32(2)
	goto L105
L98:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4528, 4)))
	if v334 != 0 {
		v343 = v334
		goto L97
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4532, 4)))
	if v338 != 0 {
		v343 = v338
		goto L97
	} else {
		goto L103
	}
L101:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 64, 4)))
	if v336 != 0 {
		v343 = v336
		goto L97
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 68, 4)))
	if v340 != 0 {
		v343 = v340
		goto L97
	} else {
		goto L104
	}
L104:
	;
	v441 = int32(2)
	v449 = int32(47)
	goto L96
L105:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 4, 4)))
	if v360 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v441 = v431
	v449 = v433
	goto L96
L107:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 1280, 4)))
	v363 = v18 + int32(10)
	v364 = int32(0)
	if v363 == v364 {
		goto L113
	} else {
		goto L114
	}
L108:
	;
	v431 = v352
	goto L109
L109:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 16, 4)))
	if v432 != 0 {
		v349 = v432
		v352 = v431
		goto L105
	} else {
		goto L130
	}
L110:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 1280, 4)))
	v431 = v421 + int32(1) + v426 + v352 + int32(2)
	goto L109
L111:
	;
	goto L110
L112:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v361) {
		v393 = int32(4)
		goto L118
	} else {
		goto L119
	}
L113:
	;
	v369 = int32(1)
	if base.Ui32(v361) < base.Ui32(int32(128)) {
		v421 = v369
		goto L111
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v372 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))) = uint8(v372)
	v374 = int32(1)
	v376 = v18 + int32(11)
	if base.Ui32(int32(127)) < base.Ui32(v361) {
		v380 = v374
		v381 = v376
		goto L112
	} else {
		goto L117
	}
L116:
	;
	v380 = v369
	v381 = v364
	goto L112
L117:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 1))) = uint8(v361)
	v421 = v374
	goto L111
L118:
	;
	if v363 != 0 {
		goto L124
	} else {
		goto L125
	}
L119:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v361) {
		v393 = int32(3)
		goto L118
	} else {
		goto L120
	}
L120:
	;
	if base.Ui32(v361) < base.Ui32(int32(256)) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v392 = int32(1)
	goto L123
L122:
	;
	v392 = int32(2)
	goto L123
L123:
	;
	v393 = v392
	goto L118
L124:
	;
	v395 = v393 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v395)
	v399 = v380
	v400 = v393
	goto L127
L125:
	;
	goto L126
L126:
	;
	v421 = v393 + int32(1)
	goto L111
L127:
	;
	v403 = int32(255)
	v409 = int32(base.Ui32(v361) >> (uint(v400&v403<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+v381)), 0, 1))) = uint8(v409)
	v411 = int32(1)
	v412 = v399 + v411
	v414 = v400 - v411
	if v414&v403 != 0 {
		v399 = v412
		v400 = v414
		goto L127
	} else {
		goto L129
	}
L128:
	;
	v421 = v412
	goto L111
L129:
	;
	goto L128
L130:
	;
	goto L106
L131:
	;
	v488 = int32(63)
	goto L133
L132:
	;
	v488 = v472
	goto L133
L133:
	;
	v493 = l1 + int32(base.Ui32(v488&int32(65528))>>(uint(int32(3))%32))
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	v499 = v494 | int32(1)<<(uint(v488&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))) = uint8(v499)
	if v70 != 0 {
		v40 = v70
		v45 = v473
		v48 = v476
		goto L14
	} else {
		goto L134
	}
L134:
	;
	v508 = v473
	v511 = v476
	goto L1
L135:
	;
	goto L17
}
func F_TLSX_SupportExtensions(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	if l0 == int32(0) {
		return int32(0)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v6 == int32(3) {
			v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v10 != 0 {
				v12 = int32(1)
			} else {
				v12 = int32(0)
			}
		} else {
			v12 = int32(0)
		}
		if v12 != 0 {
			return int32(1)
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			return base.B2i32(v15 == int32(254))
		}
	}
}
func F_TLSX_SupportedCurve_CheckPriority(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v2
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v15 == v2 {
		v94 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v94
L2:
	;
	v19 = v15
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v26 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v32 = F_TLSX_PopulateSupportedGroups(m, l0, v11+int32(12))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v29 != 0 {
		v19 = v29
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v94 = v2
	goto L1
L9:
	;
	return int32(0)
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v32 != int32(1) {
		v84 = v32
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F_TLSX_FreeAll(m, v36, v19)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L9
	} else {
		goto L27
	}
L12:
	;
	v39 = int32(0)
	if v36 == v39 {
		v84 = v39
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v42 = v36
	goto L14
L14:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if v50 != int32(10) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v54 != 0 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if v53 != 0 {
		v42 = v53
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v84 = v39
	goto L11
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 2))))
	v62 = v54
	goto L23
L21:
	;
	goto L22
L22:
	;
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))) = uint8(v76)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v54
	v84 = v39
	goto L11
L23:
	;
	v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))))
	if v65 == v56 {
		v84 = v39
		goto L11
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v67 != 0 {
		v62 = v67
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v94 = v84
	goto L1
}
func F_TLSX_SupportedCurve_Parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v270 int32
	_ = v270
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l3 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v270
L2:
	;
	v28 = int32(-328)
	if base.Ui32(l2) < base.Ui32(int32(2)) {
		v270 = v28
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 2))) = uint16(v16)
	v19 = v14 + int32(14)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v21 = int32(3)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1, 1))))
	goto L4
L4:
	;
	if base.B2i32(v20 == v21)&base.B2i32(base.Ui32(v21) < base.Ui32(v23)) != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v270 = int32(-328)
	goto L1
L6:
	;
	if l2&int32(1) != 0 {
		v270 = v28
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1))), 0, 1))))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v35|v36<<(uint(int32(8))%32)+int32(2) != l2 {
		v270 = v28
		goto L1
	} else {
		goto L8
	}
L8:
	;
	if l2 == int32(2) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v270 = int32(0)
	goto L1
L10:
	;
	goto L11
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v46 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v54 = v46
	goto L15
L13:
	;
	goto L14
L14:
	;
	v233 = int32(2)
	goto L60
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v58 == int32(10) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v68 = int32(0)
	v71 = int32(2)
	goto L21
L18:
	;
	goto L19
L19:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 16, 4)))
	if v217 != 0 {
		v54 = v217
		goto L15
	} else {
		goto L59
	}
L20:
	;
	v208 = v68
	goto L55
L21:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v71&int32(65535))), 0, 2))))
	v77 = int32(8)
	v81 = v76<<(uint(v77)%32) | int32(base.Ui32(v76)>>(uint(v77)%32))
	v85 = v54
	goto L24
L22:
	;
	if v152 != 0 {
		goto L44
	} else {
		goto L45
	}
L23:
	;
	v158 = v71 + int32(2)
	if base.Ui32(v158&int32(65535)) < base.Ui32(l2) {
		v68 = v152
		v71 = v158
		goto L21
	} else {
		goto L43
	}
L24:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	if v93 == int32(0) {
		v152 = v68
		goto L23
	} else {
		goto L26
	}
L25:
	;
	if v68 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v97 = v81 & int32(65535)
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
	if v97 != v98 {
		v85 = v93
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = int32(0)
	v152 = v139
	goto L23
L29:
	;
	v103 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	goto L31
L31:
	;
	v114 = v68
	goto L37
L32:
	;
	return int32(0)
L33:
	;
	if v103 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v270 = int32(-125)
	goto L1
L35:
	;
	goto L36
L36:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 2))) = uint16(v81)
	v136 = v103
	v139 = v103
	goto L28
L37:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	if v122 == v97 {
		v152 = v68
		goto L23
	} else {
		goto L39
	}
L38:
	;
	v126 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L32
	} else {
		goto L41
	}
L39:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	if v124 != 0 {
		v114 = v124
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4))) = v126
	if v126 == int32(0) {
		goto L20
	} else {
		goto L42
	}
L42:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 2))) = uint16(v81)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 4, 4)))
	v136 = v132
	v139 = v68
	goto L28
L43:
	;
	goto L22
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v174 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 2))) = uint16(v162)
	v165 = v14 + int32(12)
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v167 = int32(3)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 1, 1))))
	goto L46
L46:
	;
	if base.B2i32(v166 == v167)&base.B2i32(base.Ui32(v167) < base.Ui32(v169)) != 0 {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	v270 = int32(-351)
	goto L1
L48:
	;
	v178 = v174
	goto L51
L49:
	;
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4))) = v152
	v270 = int32(0)
	goto L1
L51:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4)))
	F_wolfSSL_Free(m, v178)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L32
	} else {
		goto L53
	}
L52:
	;
	goto L50
L53:
	;
	if v186 != 0 {
		v178 = v186
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	F_wolfSSL_Free(m, v208)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L32
	} else {
		goto L57
	}
L56:
	;
	v270 = int32(-125)
	goto L1
L57:
	;
	if v213 != 0 {
		v208 = v213
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	goto L16
L60:
	;
	v241 = int32(65535)
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v233&v241)), 0, 2))))
	v245 = int32(8)
	v252 = F_TLSX_UseSupportedCurve(m, l4, (v244<<(uint(v245)%32)|int32(base.Ui32(v244)>>(uint(v245)%32)))&v241, v233)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L32
	} else {
		goto L62
	}
L61:
	;
	v270 = int32(0)
	goto L1
L62:
	;
	if base.B2i32(v252 != int32(1))&base.B2i32(v252 != int32(-173)) != 0 {
		v270 = v252
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v260 = v233 + int32(2)
	if base.Ui32(v260&int32(65535)) < base.Ui32(l2) {
		v233 = v260
		goto L60
	} else {
		goto L64
	}
L64:
	;
	goto L61
}
func F_TLSX_UsePointFormat(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	v2 = l1
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-173)
L2:
	;
	goto L3
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return v103
L5:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v74 = v73
	goto L26
L6:
	;
	v13 = v10
	goto L9
L7:
	;
	goto L8
L8:
	;
	v27 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L9:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v16 == int32(11) {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L8
L11:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	if v19 != 0 {
		v13 = v19
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	return int32(0)
L14:
	;
	if v27 == int32(0) {
		v103 = int32(-125)
		goto L4
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v2)
	v37 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v39 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v39
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 1))) = uint8(v39)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(11)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4))) = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
	v51 = v37
	goto L20
L18:
	;
	goto L19
L19:
	;
	F_wolfSSL_Free(m, v27)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L13
	} else {
		goto L25
	}
L20:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	if v55 == int32(0) {
		v103 = int32(1)
		goto L4
	} else {
		goto L22
	}
L21:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 16, 4))) = int32(0)
	F_TLSX_FreeAll(m, v55, v55)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L13
	} else {
		goto L24
	}
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v58 != int32(11) {
		v51 = v55
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	return int32(1)
L25:
	;
	return int32(-125)
L26:
	;
	if v74 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v88 = F_wolfSSL_Malloc(m, int32(8))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L13
	} else {
		goto L33
	}
L28:
	;
	return int32(-173)
L29:
	;
	goto L30
L30:
	;
	v83 = int32(1)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	if v84 == v2 {
		v103 = v83
		goto L4
	} else {
		goto L31
	}
L31:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if v86 != 0 {
		v74 = v86
		goto L26
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v88
	if v88 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	return int32(-125)
L35:
	;
	goto L36
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v2)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = int32(0)
	v103 = v83
	goto L4
}
func F_TLSX_WriteResponse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	v5 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	if l0 == v5 {
		v152 = v5
		if l3 == int32(0) {
			v162 = v5
		} else {
			v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			v157 = v156 + v152
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v157)
			v162 = v5
		}
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v16 == int32(3) {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v20 != 0 {
				v22 = int32(1)
			} else {
				v22 = int32(0)
			}
		} else {
			v22 = int32(0)
		}
		if v22 == int32(0) {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			v28 = base.B2i32(v25 == int32(254))
		} else {
			v28 = int32(1)
		}
		if l1 == int32(0) {
			v152 = v5
			if l3 == int32(0) {
				v162 = v5
			} else {
				v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
				v157 = v156 + v152
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v157)
				v162 = v5
			}
		} else {
			if v28 == int32(0) {
				v152 = v5
				if l3 == int32(0) {
					v162 = v5
				} else {
					v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
					v157 = v156 + v152
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v157)
					v162 = v5
				}
			} else {
				v33 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v33)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(0)
				switch l2 - int32(2) {
				case 0:
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
					v43 = v41 - int32(192)
					if base.Ui32(v43) <= base.Ui32(int32(16)) {
						if int32(1)<<(uint(v43)%32)&int32(69633) != 0 {
						} else {
							if v41 == int32(19) {
							} else {
								v68 = int32(8)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 17, 1))) = uint8(v68)
							}
						}
					} else {
						if v41 == int32(19) {
						} else {
							v68 = int32(8)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 17, 1))) = uint8(v68)
						}
					}
					v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v70)
					v73 = v11 + int32(14)
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
					v75 = int32(3)
					v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1, 1))))
					if base.B2i32(v74 == v75)&base.B2i32(base.Ui32(v75) < base.Ui32(v77)) != 0 {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(-1)
						v83 = int32(255)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v83)
						v85 = int32(63479)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 2))) = uint16(v85)
					} else {
						v87 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 22, 1))) = uint8(v87)
					}
				default:
				case 4:
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 8))) = int64(-1)
					v48 = int32(255)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 1))) = uint8(v48)
					v50 = int32(63479)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 2))) = uint16(v50)
				case 6:
					v52 = int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 23, 1))) = uint8(v52)
					v54 = int32(2056)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 21, 2))) = uint16(v54)
					v56 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 17, 1))) = uint8(v56)
				case 9:
					v58 = int32(223)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 1))) = uint8(v58)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 17, 8))) = int64(-1)
				}
				v91 = int32(2)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 2))) = uint16(v91)
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v100 = F_TLSX_Write(m, v93, l1+v91, v11+int32(16), l2, v11+int32(30))
				mBase = m.M
				if v100 != 0 {
					v162 = v100
				} else {
					v102 = base.B2i32(l2 == int32(2))
					if l2 == int32(2) {
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
						if v105&int32(16384) != 0 {
							v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 2))) = uint16(v109)
							v112 = v11 + int32(12)
							v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
							v114 = int32(3)
							v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 1, 1))))
							v120 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 2))))
							if base.B2i32(v113 == v114)&base.B2i32(base.Ui32(v114) < base.Ui32(v116)) != 0 {
								v135 = v120
							} else {
								v122 = int32(5888)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v120)), 0, 2))) = uint16(v122)
								v129 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+(v120+int32(2))&int32(65535))), 0, 2))) = uint16(v129)
								v135 = v120 + int32(4)
							}
						} else {
							v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 2))))
							v135 = v108
						}
					} else {
						v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 30, 2))))
						v135 = v108
					}
					if v102&base.B2i32(base.Ui32(v135&int32(65535)) < base.Ui32(int32(3))) != 0 {
						v152 = v135
					} else {
						v142 = v135 - int32(2)
						v143 = int32(8)
						v149 = v142<<(uint(v143)%32) | int32(base.Ui32(v142&int32(65280))>>(uint(v143)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v149)
						v152 = v135
					}
					if l3 == int32(0) {
						v162 = v5
					} else {
						v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
						v157 = v156 + v152
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v157)
						v162 = v5
					}
				}
			}
		}
	}
	m.G0 = v11 + int32(32)
	return v162
}
