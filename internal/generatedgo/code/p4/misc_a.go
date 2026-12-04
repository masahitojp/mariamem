package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AddHeaders(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v2 = l1
	v3 = l2
	if l0 == int32(0) {
	} else {
		v9 = int32(22)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v9)
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 494, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v11)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 495, 1))))
		if base.Ui32(int32(4)) <= base.Ui32(v13) {
			v17 = int32(3)
		} else {
			v17 = v13
		}
		if v11 != int32(3) {
			v20 = v13
		} else {
			v20 = v17
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v20)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 806, 1))))
		if v22&int32(64) != 0 {
		} else {
			v26 = v2 + int32(4)
			v27 = int32(8)
			v33 = v26<<(uint(v27)%32) | int32(base.Ui32(v26&int32(65280))>>(uint(v27)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 2))) = uint16(v33)
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))) = uint8(v3)
	v41 = int32(base.Ui32(v2) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))) = uint8(v41)
	v44 = int32(base.Ui32(v2) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v44)
	return
}
func F_AddSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v21 int32
	_ = v21
	var v38 int32
	_ = v38
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v6
	base.MemoryFill(m, v12+int32(16), v6, int32(120))
	v21 = int32(-148)
	if l4 <= int32(1330348566) {
		if l4 <= int32(1280016918) {
			if l4 != int32(826901015) {
				if l4 != int32(1246462487) {
					v135 = v21
				} else {
					v63 = int32(15940097)
					v65 = v63
					v68 = int32(8)
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 113, 1))) = uint8(v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
					v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
					mBase = m.M
					if v85 != 0 {
						v135 = v85
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v88 = v87 + l1
						if base.Ui32(v88) < base.Ui32(int32(128)) {
							v102 = int32(1)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v88) {
								v102 = int32(5)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v88) {
									v102 = int32(4)
								} else {
									if base.Ui32(v88) < base.Ui32(int32(256)) {
										v101 = int32(2)
									} else {
										v101 = int32(3)
									}
									v102 = v101
								}
							}
						}
						if l0 == int32(0) {
						} else {
							if l1 == int32(0) {
							} else {
								base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
						v112 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
						v114 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
						v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
						mBase = m.M
						if l0 == v112 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							if v122 != 0 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								if v122 != 0 {
									v132 = v122
								} else {
									v132 = v131
								}
								v135 = v132
							} else {
								v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
								mBase = m.M
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v135 = v130
							}
						}
					}
				}
			} else {
				v65 = int32(15940066)
				v68 = int32(7)
				v69 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 113, 1))) = uint8(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v68
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
				v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
				mBase = m.M
				if v85 != 0 {
					v135 = v85
				} else {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v88 = v87 + l1
					if base.Ui32(v88) < base.Ui32(int32(128)) {
						v102 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v88) {
							v102 = int32(5)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v88) {
								v102 = int32(4)
							} else {
								if base.Ui32(v88) < base.Ui32(int32(256)) {
									v101 = int32(2)
								} else {
									v101 = int32(3)
								}
								v102 = v101
							}
						}
					}
					if l0 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
					v112 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
					v114 = int32(7)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
					v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
					mBase = m.M
					if l0 == v112 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						if v122 != 0 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
							mBase = m.M
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v135 = v130
						}
					}
				}
			}
		} else {
			if l4 == int32(1280016919) {
				v63 = int32(15940081)
				v65 = v63
				v68 = int32(8)
				v69 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 113, 1))) = uint8(v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v68
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
				v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
				mBase = m.M
				if v85 != 0 {
					v135 = v85
				} else {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v88 = v87 + l1
					if base.Ui32(v88) < base.Ui32(int32(128)) {
						v102 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v88) {
							v102 = int32(5)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v88) {
								v102 = int32(4)
							} else {
								if base.Ui32(v88) < base.Ui32(int32(256)) {
									v101 = int32(2)
								} else {
									v101 = int32(3)
								}
								v102 = v101
							}
						}
					}
					if l0 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
					v112 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
					v114 = int32(7)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
					v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
					mBase = m.M
					if l0 == v112 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						if v122 != 0 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
							mBase = m.M
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v135 = v130
						}
					}
				}
			} else {
				if l4 != int32(1296794135) {
					v135 = v21
				} else {
					v63 = int32(15940089)
					v65 = v63
					v68 = int32(8)
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 113, 1))) = uint8(v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
					v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
					mBase = m.M
					if v85 != 0 {
						v135 = v85
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v88 = v87 + l1
						if base.Ui32(v88) < base.Ui32(int32(128)) {
							v102 = int32(1)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v88) {
								v102 = int32(5)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v88) {
									v102 = int32(4)
								} else {
									if base.Ui32(v88) < base.Ui32(int32(256)) {
										v101 = int32(2)
									} else {
										v101 = int32(3)
									}
									v102 = v101
								}
							}
						}
						if l0 == int32(0) {
						} else {
							if l1 == int32(0) {
							} else {
								base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
						v112 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
						v114 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
						v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
						mBase = m.M
						if l0 == v112 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							if v122 != 0 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								if v122 != 0 {
									v132 = v122
								} else {
									v132 = v131
								}
								v135 = v132
							} else {
								v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
								mBase = m.M
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v135 = v130
							}
						}
					}
				}
			}
		}
	} else {
		v38 = int32(9)
		switch l4 - int32(2025223206) {
		case 0:
			v58 = int32(15940003)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 1:
			v58 = int32(15940012)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 2:
			v58 = int32(15940057)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 3:
			v58 = int32(15940030)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 4, 5, 7:
			v135 = v21
		case 6:
			v58 = int32(15940021)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 8:
			v58 = int32(15940039)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		case 9:
			v58 = int32(15940048)
			v59 = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
			v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
			mBase = m.M
			if v85 != 0 {
				v135 = v85
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
				v88 = v87 + l1
				if base.Ui32(v88) < base.Ui32(int32(128)) {
					v102 = int32(1)
				} else {
					if base.Ui32(int32(16777215)) < base.Ui32(v88) {
						v102 = int32(5)
					} else {
						if base.Ui32(int32(65535)) < base.Ui32(v88) {
							v102 = int32(4)
						} else {
							if base.Ui32(v88) < base.Ui32(int32(256)) {
								v101 = int32(2)
							} else {
								v101 = int32(3)
							}
							v102 = v101
						}
					}
				}
				if l0 == int32(0) {
				} else {
					if l1 == int32(0) {
					} else {
						base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
				v112 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
				v114 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
				v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
				mBase = m.M
				if l0 == v112 {
					v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v122 != 0 {
						v132 = v122
					} else {
						v132 = v131
					}
					v135 = v132
				} else {
					if v122 != 0 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
						mBase = m.M
						v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v135 = v130
					}
				}
			}
		default:
			if l4 == int32(1330348567) {
				v58 = int32(15940073)
				v59 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v58
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v59
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
				v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
				mBase = m.M
				if v85 != 0 {
					v135 = v85
				} else {
					v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					v88 = v87 + l1
					if base.Ui32(v88) < base.Ui32(int32(128)) {
						v102 = int32(1)
					} else {
						if base.Ui32(int32(16777215)) < base.Ui32(v88) {
							v102 = int32(5)
						} else {
							if base.Ui32(int32(65535)) < base.Ui32(v88) {
								v102 = int32(4)
							} else {
								if base.Ui32(v88) < base.Ui32(int32(256)) {
									v101 = int32(2)
								} else {
									v101 = int32(3)
								}
								v102 = v101
							}
						}
					}
					if l0 == int32(0) {
					} else {
						if l1 == int32(0) {
						} else {
							base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
					v112 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
					v114 = int32(7)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
					v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
					mBase = m.M
					if l0 == v112 {
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v122 != 0 {
							v132 = v122
						} else {
							v132 = v131
						}
						v135 = v132
					} else {
						if v122 != 0 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
							mBase = m.M
							v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v135 = v130
						}
					}
				}
			} else {
				if l4 != int32(2140104148) {
					v135 = v21
				} else {
					v65 = int32(15940105)
					v68 = int32(3)
					v69 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 113, 1))) = uint8(v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v65
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 4))) = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4))) = l2
					v85 = F_SizeASN_Items(m, int32(15942136), v12+int32(56), int32(4), v12+int32(12))
					mBase = m.M
					if v85 != 0 {
						v135 = v85
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						v88 = v87 + l1
						if base.Ui32(v88) < base.Ui32(int32(128)) {
							v102 = int32(1)
						} else {
							if base.Ui32(int32(16777215)) < base.Ui32(v88) {
								v102 = int32(5)
							} else {
								if base.Ui32(int32(65535)) < base.Ui32(v88) {
									v102 = int32(4)
								} else {
									if base.Ui32(v88) < base.Ui32(int32(256)) {
										v101 = int32(2)
									} else {
										v101 = int32(3)
									}
									v102 = v101
								}
							}
						}
						if l0 == int32(0) {
						} else {
							if l1 == int32(0) {
							} else {
								base.MemoryCopy(m, l0+v102+int32(1), l0, l1)
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1
						v112 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v112
						v114 = int32(7)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 1))) = uint8(v114)
						v122 = F_SizeASN_Items(m, int32(15942128), v12+int32(16), int32(6), v12+int32(12))
						mBase = m.M
						if l0 == v112 {
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v122 != 0 {
								v132 = v122
							} else {
								v132 = v131
							}
							v135 = v132
						} else {
							if v122 != 0 {
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								if v122 != 0 {
									v132 = v122
								} else {
									v132 = v131
								}
								v135 = v132
							} else {
								v129 = F_SetASN_Items(m, int32(15942128), v12+int32(16), int32(6), l0)
								mBase = m.M
								v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v135 = v130
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v12 + int32(144)
	return v135
}
func F_AltNameDup(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	v6 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v6 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v10 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = v10
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v6, v10, v12, v12__h)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v19 == v10 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	return int32(0)
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 8))) = int64(4294967296)
	v45 = v6
	goto L16
L7:
	;
	if v17 <= int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v24 = F_strlen(m, v19)
	mBase = m.M
	v25 = v24
	goto L10
L9:
	;
	v25 = v17
	goto L10
L10:
	;
	v28 = F_wolfSSL_Malloc(m, v25+int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v28 == int32(0) {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v25 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	base.MemoryCopy(m, v28, v19, v25)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v25)), 0, 1))) = uint8(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v28
	return v6
L16:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	if v49 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	if v50 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L1
	} else {
		goto L25
	}
L21:
	;
	F_wolfSSL_Free(m, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L1
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4))) = int32(0)
	goto L20
L24:
	;
	goto L23
L25:
	;
	if v48 != 0 {
		v45 = v48
		goto L16
	} else {
		goto L26
	}
L26:
	;
	goto L17
}
func F_add_compiled_collation(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2<<(uint(int32(2))%32))), 18919296, 4))) = l0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6 | int32(512)
	v11 = F_my_hash_insert(m, int32(18935680), l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v15 != 0 {
			v17 = F_my_hash_insert(m, int32(18935744), l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return int32(0)
			}
		} else {
			return int32(0)
		}
	}
}
func F_asin(m *base.Module, l0 float64) float64 {
	var v7 int64
	_ = v7
	var v12 int32
	_ = v12
	var v36 float64
	_ = v36
	var v71 float64
	_ = v71
	var v75 float64
	_ = v75
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v112 float64
	_ = v112
	var v117 float64
	_ = v117
	var v121 float64
	_ = v121
	var v130 float64
	_ = v130
	var v139 float64
	_ = v139
	var v143 float64
	_ = v143
	var v144 float64
	_ = v144
	v7 = base.I64_reinterpret_f64(l0)
	v12 = base.I32_wrap_i64(int64(base.Ui64(v7)>>(uint(int64(32))%64))) & int32(2147483647)
	if base.Ui32(int32(1072693248)) <= base.Ui32(v12) {
		if base.I32_wrap_i64(v7)|(v12-int32(1072693248)) == int32(0) {
			return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
		} else {
			return base.F64_div(float64(0), base.F64_sub(l0, l0))
		}
	} else {
		if base.Ui32(v12) <= base.Ui32(int32(1071644671)) {
			if base.Ui32(v12+int32(-1048576)) < base.Ui32(int32(1044381696)) {
				v144 = l0
				return v144
			} else {
				v36 = base.F64_mul(l0, l0)
				return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, base.F64_add(base.F64_mul(v36, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
			}
		} else {
			v71 = float64(1)
			v75 = base.F64_mul(base.F64_sub(v71, base.F64_abs(l0)), float64(0.5))
			v106 = base.F64_div(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, base.F64_add(base.F64_mul(v75, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), v71))
			v107 = base.F64_sqrt(v75)
			if base.Ui32(int32(1072640819)) <= base.Ui32(v12) {
				v112 = base.F64_add(base.F64_mul(v107, v106), v107)
				v139 = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(v112, v112), float64(-6.123233995736766e-17)))
			} else {
				v117 = float64(0.7853981633974483)
				v121 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(v107) & int64(-4294967296))
				v130 = base.F64_div(base.F64_sub(v75, base.F64_mul(v121, v121)), base.F64_add(v107, v121))
				v139 = base.F64_add(base.F64_sub(base.F64_sub(v117, base.F64_add(v121, v121)), base.F64_sub(base.F64_mul(base.F64_add(v107, v107), v106), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(v130, v130)))), v117)
			}
			if v7 < int64(0) {
				v143 = base.F64_neg(v139)
			} else {
				v143 = v139
			}
			v144 = v143
			return v144
		}
	}
}
