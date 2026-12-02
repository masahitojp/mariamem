package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_SendCertificateStatus(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	if l0 == int32(0) {
		return int32(-173)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		if v9 != 0 {
			v20 = v9 + int32(4)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 328, 4)))
			if v13 != 0 {
				v20 = v13 + int32(4)
			} else {
				v20 = v12 + int32(104)
			}
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
		if v21 != 0 {
			v22 = int32(0)
		} else {
			v22 = int32(-173)
		}
		return v22
	}
}
func F_SendFatalAlertOnly(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v3 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
	if v5 == int32(2) {
		v63 = v3
		return v63
	} else {
		v8 = int32(50)
		if l1 <= int32(-344) {
			v12 = l1 + int32(395)
			if base.Ui32(v12) <= base.Ui32(int32(22)) {
				if int32(1)<<(uint(v12)%32)&int32(4194309) == int32(0) {
					if l1 == int32(-502) {
						v37 = v8
					} else {
						v37 = int32(40)
					}
				} else {
					v37 = int32(10)
				}
			} else {
				if l1 == int32(-502) {
					v37 = v8
				} else {
					v37 = int32(40)
				}
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
			if v38 == int32(0) {
				v60 = F_SendAlert_ex(m, l0, int32(2), v37)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					v63 = v60
					return v63
				}
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
				v44 = F_SendAlert_ex(m, l0, v38, v41)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					if v44 == int32(0) {
						v60 = F_SendAlert_ex(m, l0, int32(2), v37)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							v63 = v60
							return v63
						}
					} else {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v50 == int32(2) {
							v63 = v44
							return v63
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v37
							return v44
						}
					}
				}
			}
		} else {
			switch l1 + int32(343) {
			case 0, 16, 20:
				v63 = v3
				return v63
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38:
				v37 = int32(40)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v38 == int32(0) {
					v60 = F_SendAlert_ex(m, l0, int32(2), v37)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v63 = v60
						return v63
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v44 = F_SendAlert_ex(m, l0, v38, v41)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v60 = F_SendAlert_ex(m, l0, int32(2), v37)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = v60
								return v63
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v50 == int32(2) {
								v63 = v44
								return v63
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v37
								return v44
							}
						}
					}
				}
			case 15:
				v37 = v8
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v38 == int32(0) {
					v60 = F_SendAlert_ex(m, l0, int32(2), v37)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v63 = v60
						return v63
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v44 = F_SendAlert_ex(m, l0, v38, v41)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v60 = F_SendAlert_ex(m, l0, int32(2), v37)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = v60
								return v63
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v50 == int32(2) {
								v63 = v44
								return v63
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v37
								return v44
							}
						}
					}
				}
			case 35:
				return int32(-308)
			case 39:
				v37 = int32(51)
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v38 == int32(0) {
					v60 = F_SendAlert_ex(m, l0, int32(2), v37)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v63 = v60
						return v63
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v44 = F_SendAlert_ex(m, l0, v38, v41)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v60 = F_SendAlert_ex(m, l0, int32(2), v37)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = v60
								return v63
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v50 == int32(2) {
								v63 = v44
								return v63
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v37
								return v44
							}
						}
					}
				}
			default:
				switch l1 + int32(229) {
				case 0:
					v37 = int32(51)
				case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
					v37 = int32(40)
				case 12:
					v37 = int32(20)
				default:
					if l1 == int32(-140) {
						v37 = v8
					} else {
						v37 = int32(40)
					}
				}
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v38 == int32(0) {
					v60 = F_SendAlert_ex(m, l0, int32(2), v37)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						v63 = v60
						return v63
					}
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v44 = F_SendAlert_ex(m, l0, v38, v41)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						if v44 == int32(0) {
							v60 = F_SendAlert_ex(m, l0, int32(2), v37)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = v60
								return v63
							}
						} else {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v50 == int32(2) {
								v63 = v44
								return v63
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v37
								return v44
							}
						}
					}
				}
			}
		}
	}
}
func F_SendHandshakeMsg(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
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
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	v10 = int32(-173)
	if l0 == int32(0) {
		v198 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v198
L2:
	;
	if l1 == int32(0) {
		v198 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if base.Ui32(v15) <= base.Ui32(l1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if base.Ui32(l1) < base.Ui32(v15+v17) {
		v198 = v10
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v21 = l2 + int32(4)
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v22 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L6
L8:
	;
	v27 = F_HashRaw(m, l0, l1+int32(5), v21)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	goto L14
L11:
	;
	return int32(0)
L12:
	;
	if v27 != 0 {
		v198 = v27
		goto L1
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	if base.Ui32(v41) < base.Ui32(v21) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v190 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v190
	v198 = v190
	goto L1
L16:
	;
	v43 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v43)
	v45 = int32(16384)
	v46 = v21 - v41
	if base.Ui32(v45) <= base.Ui32(v46) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v49 = v45
	goto L21
L20:
	;
	v49 = v46
	goto L21
L21:
	;
	v51 = v49 + int32(5)
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v52 == int32(0) {
		v77 = v51
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v78 = F_CheckAvailableSize(m, l0, v77)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L11
	} else {
		goto L32
	}
L23:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v55 == int32(0) {
		v77 = v51
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v58 == int32(2) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v77 = v74 + v51
	goto L22
L26:
	;
	v61 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	if v64 == int32(9) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
	v70 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v74 = v68 + (v69 + v70)
	goto L25
L29:
	;
	v67 = v61
	goto L31
L30:
	;
	v67 = v61 + int32(8)
	goto L31
L31:
	;
	v74 = v67
	goto L25
L32:
	;
	if v78 != 0 {
		v198 = v78
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	if v80 == int32(0) {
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
	v87 = l1 + v41 + int32(5)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v91 = v88 + (v80 + v89)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v92 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v138 + v136
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v141 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L38:
	;
	v107 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))) = uint8(v107)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 1, 1))) = uint8(v109)
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v111) {
		goto L43
	} else {
		goto L44
	}
L39:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v95 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v99 = int32(0)
	v103 = F_BuildMessage(m, l0, v91, v77, v87, v49, int32(22), v99, v99, v99, v99)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L11
	} else {
		goto L41
	}
L41:
	;
	if int32(0) <= v103 {
		v136 = v103
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v198 = v103
	goto L1
L43:
	;
	v115 = int32(3)
	goto L45
L44:
	;
	v115 = v111
	goto L45
L45:
	;
	if v109 != int32(3) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v118 = v111
	goto L48
L47:
	;
	v118 = v115
	goto L48
L48:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 2, 1))) = uint8(v118)
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v120&int32(64) == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v125 = int32(8)
	v131 = v49<<(uint(v125)%32) | int32(base.Ui32(v49&int32(65280))>>(uint(v125)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 3, 2))) = uint16(v131)
	goto L51
L50:
	;
	goto L51
L51:
	;
	if v49 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	base.MemoryCopy(m, v91+int32(5), v87, v49)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v136 = v77
	goto L37
L55:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v176 + v49
	v179 = int32(0)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v180&int32(4) == v179 {
		goto L61
	} else {
		goto L62
	}
L56:
	;
	if v136 == int32(0) {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
	if v146 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v149 == int32(1) {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
	m.T0[v146].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v153<<(uint(int32(4))%32)|v153)&int32(3855)+v159<<(uint(int32(8))%32)&int32(3840)|v159<<(uint(int32(12))%32)&int32(983040), int32(22), v91, v136, l0, v171)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L11
	} else {
		goto L60
	}
L60:
	;
	goto L55
L61:
	;
	v185 = F_SendBuffered(m, l0)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L11
	} else {
		goto L64
	}
L62:
	;
	v187 = v179
	goto L63
L63:
	;
	if v187 == int32(0) {
		goto L14
	} else {
		goto L65
	}
L64:
	;
	v187 = v185
	goto L63
L65:
	;
	v198 = v187
	goto L1
}
func F_SendServerHello(m *base.Module, l0 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303, v303__h uint64
	_, _ = v303, v303__h
	var v307, v307__h uint64
	_, _ = v307, v307__h
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
	v18 = int32(32)
	v19 = v15 << (uint(int32(1)) % 32) & v18
	v21 = v19 ^ v18
	v23 = v21 + int32(38)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))) = uint16(v23)
	v27 = v11 + int32(14)
	v32 = m.G0
	v34 = v32 - v18
	m.G0 = v34
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))) = uint16(v2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(0)
	switch v2 {
	case 0:
		v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
		v48 = v46 - int32(192)
		if base.Ui32(v48) <= base.Ui32(int32(16)) {
			if int32(1)<<(uint(v48)%32)&int32(69633) != 0 {
			} else {
				if v46 == int32(19) {
				} else {
					v75 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 17, 1))) = uint8(v75)
				}
			}
		} else {
			if v46 == int32(19) {
			} else {
				v75 = int32(8)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 17, 1))) = uint8(v75)
			}
		}
		v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 2))) = uint16(v77)
		v81 = F_IsAtLeastTLSv1_3(m, v34+int32(14))
		mBase = m.M
		if v81 != 0 {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(-1)
			v84 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 1))) = uint8(v84)
			v86 = int32(247)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 21, 1))) = uint8(v86)
			v90 = v86
		} else {
			v90 = int32(8)
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 22, 1))) = uint8(v90)
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		if v96&int32(16384) == int32(0) {
			v109 = v2
		} else {
			v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 2))) = uint16(v101)
			v105 = F_IsAtLeastTLSv1_3(m, v34+int32(12))
			mBase = m.M
			if v105 != 0 {
				v109 = v2
			} else {
				v106 = int32(4)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))) = uint16(v106)
				v109 = v106
			}
		}
		v112 = F_IsTLS(m, l0)
		mBase = m.M
		if v112 == int32(0) {
			v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v115 != int32(254) {
				v126 = v109
				v129 = int32(0)
				if v126 == v129 {
					v142 = v129
				} else {
					v133 = v126
					v142 = v133 + int32(2)
				}
				v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
				v144 = v142 + v143
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
				v147 = int32(0)
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
				mBase = m.M
				if v123 != 0 {
					v147 = v123
				} else {
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
					v126 = v124
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				}
			}
		} else {
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
			mBase = m.M
			if v123 != 0 {
				v147 = v123
			} else {
				v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
				v126 = v124
				v129 = int32(0)
				if v126 == v129 {
					v142 = v129
				} else {
					v133 = v126
					v142 = v133 + int32(2)
				}
				v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
				v144 = v142 + v143
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
				v147 = int32(0)
			}
		}
	default:
		v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
		if v96&int32(16384) == int32(0) {
			v109 = v2
		} else {
			v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 2))) = uint16(v101)
			v105 = F_IsAtLeastTLSv1_3(m, v34+int32(12))
			mBase = m.M
			if v105 != 0 {
				v109 = v2
			} else {
				v106 = int32(4)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))) = uint16(v106)
				v109 = v106
			}
		}
		v112 = F_IsTLS(m, l0)
		mBase = m.M
		if v112 == int32(0) {
			v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
			if v115 != int32(254) {
				v126 = v109
				v129 = int32(0)
				if v126 == v129 {
					v142 = v129
				} else {
					v133 = v126
					v142 = v133 + int32(2)
				}
				v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
				v144 = v142 + v143
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
				v147 = int32(0)
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
				mBase = m.M
				if v123 != 0 {
					v147 = v123
				} else {
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
					v126 = v124
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				}
			}
		} else {
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
			v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
			mBase = m.M
			if v123 != 0 {
				v147 = v123
			} else {
				v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
				v126 = v124
				v129 = int32(0)
				if v126 == v129 {
					v142 = v129
				} else {
					v133 = v126
					v142 = v133 + int32(2)
				}
				v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
				v144 = v142 + v143
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
				v147 = int32(0)
			}
		}
	case 4:
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 8))) = int64(-1)
		v63 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 1))) = uint8(v63)
		v65 = int32(63479)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 21, 2))) = uint16(v65)
		if l0 == int32(0) {
			v133 = v2
			v142 = v133 + int32(2)
			v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
			v144 = v142 + v143
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
			v147 = int32(0)
		} else {
			v109 = v2
			v112 = F_IsTLS(m, l0)
			mBase = m.M
			if v112 == int32(0) {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v115 != int32(254) {
					v126 = v109
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
					mBase = m.M
					if v123 != 0 {
						v147 = v123
					} else {
						v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
						v126 = v124
						v129 = int32(0)
						if v126 == v129 {
							v142 = v129
						} else {
							v133 = v126
							v142 = v133 + int32(2)
						}
						v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
						v144 = v142 + v143
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
						v147 = int32(0)
					}
				}
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
				mBase = m.M
				if v123 != 0 {
					v147 = v123
				} else {
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
					v126 = v124
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				}
			}
		}
	case 6:
		v51 = int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 23, 1))) = uint8(v51)
		v53 = int32(2056)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 21, 2))) = uint16(v53)
		v55 = int32(8)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 17, 1))) = uint8(v55)
		if l0 == int32(0) {
			v133 = v2
			v142 = v133 + int32(2)
			v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
			v144 = v142 + v143
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
			v147 = int32(0)
		} else {
			v109 = v2
			v112 = F_IsTLS(m, l0)
			mBase = m.M
			if v112 == int32(0) {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v115 != int32(254) {
					v126 = v109
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
					mBase = m.M
					if v123 != 0 {
						v147 = v123
					} else {
						v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
						v126 = v124
						v129 = int32(0)
						if v126 == v129 {
							v142 = v129
						} else {
							v133 = v126
							v142 = v133 + int32(2)
						}
						v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
						v144 = v142 + v143
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
						v147 = int32(0)
					}
				}
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
				mBase = m.M
				if v123 != 0 {
					v147 = v123
				} else {
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
					v126 = v124
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				}
			}
		}
	case 9:
		v57 = int32(223)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 1))) = uint8(v57)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 17, 8))) = int64(-1)
		if l0 == int32(0) {
			v133 = v2
			v142 = v133 + int32(2)
			v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
			v144 = v142 + v143
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
			v147 = int32(0)
		} else {
			v109 = v2
			v112 = F_IsTLS(m, l0)
			mBase = m.M
			if v112 == int32(0) {
				v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				if v115 != int32(254) {
					v126 = v109
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
					v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
					mBase = m.M
					if v123 != 0 {
						v147 = v123
					} else {
						v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
						v126 = v124
						v129 = int32(0)
						if v126 == v129 {
							v142 = v129
						} else {
							v133 = v126
							v142 = v133 + int32(2)
						}
						v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
						v144 = v142 + v143
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
						v147 = int32(0)
					}
				}
			} else {
				v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
				v123 = F_TLSX_GetSize(m, v118, v34+int32(16), int32(2), v34+int32(30))
				mBase = m.M
				if v123 != 0 {
					v147 = v123
				} else {
					v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 30, 2))))
					v126 = v124
					v129 = int32(0)
					if v126 == v129 {
						v142 = v129
					} else {
						v133 = v126
						v142 = v133 + int32(2)
					}
					v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))))
					v144 = v142 + v143
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 2))) = uint16(v144)
					v147 = int32(0)
				}
			}
		}
	}
	m.G0 = v34 + int32(32)
	if v147 != 0 {
		v529 = v147
		m.G0 = v11 + int32(16)
		return v529
	} else {
		v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
		v156 = v154 + int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v156
		v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
		if v158 == int32(0) {
			v167 = v156
		} else {
			v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
			if v161 == int32(0) {
				v167 = v156
			} else {
				v165 = v154 + int32(111)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v165
				v167 = v165
			}
		}
		v168 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v168)
		v170 = F_CheckAvailableSize(m, l0, v167)
		mBase = m.M
		v173 = m.ExcPending
		if v173 != 0 {
			return int32(0)
		} else {
			if v170 != 0 {
				v529 = v170
				m.G0 = v11 + int32(16)
				return v529
			} else {
				v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 14, 2))))
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
				v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
				v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
				v179 = v175 + (v176 + v177)
				if v176 == int32(0) {
				} else {
					v182 = int32(22)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v182)
					v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 1, 1))) = uint8(v184)
					v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
					if base.Ui32(int32(4)) <= base.Ui32(v186) {
						v190 = int32(3)
					} else {
						v190 = v186
					}
					if v184 != int32(3) {
						v193 = v186
					} else {
						v193 = v190
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 2, 1))) = uint8(v193)
					v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(806))), 0, 1))))
					if v197&int32(64) != 0 {
					} else {
						v201 = v174 + int32(4)
						v202 = int32(8)
						v208 = v201<<(uint(v202)%32) | int32(base.Ui32(v201&int32(65280))>>(uint(v202)%32))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 3, 2))) = uint16(v208)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 1))) = uint8(v174)
				v213 = int32(2)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 5, 2))) = uint16(v213)
				v216 = int32(base.Ui32(v174) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 7, 1))) = uint8(v216)
				v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 9, 1))) = uint8(v218)
				v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 10, 1))) = uint8(v220)
				v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(805))), 0, 1))))
				if v224&int32(128) == int32(0) {
					v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4)))
					v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 1, 1))))
					v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
					if l0 == int32(0) {
						v237 = int32(0)
					} else {
						v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
						v237 = v236
					}
					if v237&int32(536870912) != 0 {
						v260 = int32(32)
						v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
						v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
						if v263 != int32(3) {
							v294 = v260
						} else {
							v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
							if v266 != int32(3) {
								v294 = v260
							} else {
								if l0 == int32(0) {
									v273 = int32(0)
								} else {
									v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
									v273 = v272
								}
								if v273&int32(134217728) != 0 {
									v294 = v260
								} else {
									v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
									if v276 == int32(3) {
										v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
										if base.Ui32(int32(2)) < base.Ui32(v279) {
											v294 = v260
										} else {
											v282 = int32(15919298)
											v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
											v290 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
											v294 = int32(24)
										}
									} else {
										v282 = int32(15919298)
										v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
										v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
										v290 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
										v294 = int32(24)
									}
								}
							}
						}
					} else {
						if v232&int32(255) != int32(3) {
							v260 = int32(32)
							v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
							v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
							if v263 != int32(3) {
								v294 = v260
							} else {
								v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
								if v266 != int32(3) {
									v294 = v260
								} else {
									if l0 == int32(0) {
										v273 = int32(0)
									} else {
										v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
										v273 = v272
									}
									if v273&int32(134217728) != 0 {
										v294 = v260
									} else {
										v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
										if v276 == int32(3) {
											v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
											if base.Ui32(int32(2)) < base.Ui32(v279) {
												v294 = v260
											} else {
												v282 = int32(15919298)
												v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
												v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
												v290 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
												v294 = int32(24)
											}
										} else {
											v282 = int32(15919298)
											v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
											v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
											v290 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
											v294 = int32(24)
										}
									}
								}
							}
						} else {
							if base.Ui32(v231&int32(255)) < base.Ui32(int32(4)) {
								v260 = int32(32)
								v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
								v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))))
								if v263 != int32(3) {
									v294 = v260
								} else {
									v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 1, 1))))
									if v266 != int32(3) {
										v294 = v260
									} else {
										if l0 == int32(0) {
											v273 = int32(0)
										} else {
											v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
											v273 = v272
										}
										if v273&int32(134217728) != 0 {
											v294 = v260
										} else {
											v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											if v276 == int32(3) {
												v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
												if base.Ui32(int32(2)) < base.Ui32(v279) {
													v294 = v260
												} else {
													v282 = int32(15919298)
													v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
													v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
													v290 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
													v294 = int32(24)
												}
											} else {
												v282 = int32(15919298)
												v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v283
												v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v285
												v290 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
												v294 = int32(24)
											}
										}
									}
								}
							} else {
								v248 = int32(15919298)
								v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 3, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 38, 4))) = v249
								v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 15919298, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 35, 4))) = v251
								v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
								if v253 != int32(3) {
									v290 = int32(0)
								} else {
									v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
									if base.Ui32(v257) <= base.Ui32(int32(2)) {
										v290 = int32(0)
									} else {
										v290 = int32(1)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 42, 1))) = uint8(v290)
								v294 = int32(24)
							}
						}
					}
					v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
					v298 = v179 + int32(11)
					v299 = F_wc_RNG_GenerateBlock(m, v296, v298, v294)
					mBase = m.M
					v300 = m.ExcPending
					if v300 != 0 {
						return int32(0)
					} else {
						if v299 != 0 {
							v529 = v299
							m.G0 = v11 + int32(16)
							return v529
						} else {
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							base.Simd_p_fx39(m, v298, v301)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 43, 1))) = uint8(v21)
							v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							v313 = v179 + int32(44)
							v314 = F_wc_RNG_GenerateBlock(m, v311, v313, v21)
							mBase = m.M
							v315 = m.ExcPending
							if v315 != 0 {
								return int32(0)
							} else {
								if v314 != 0 {
									v529 = v314
									m.G0 = v11 + int32(16)
									return v529
								} else {
									if v21 != 0 {
										v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										base.MemoryCopy(m, v316+int32(84), v313, v21)
									} else {
									}
									v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 116, 1))) = uint8(v21)
									v342 = v179 - v19
									v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(76))), 0, 1))) = uint8(v345)
									v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(77))), 0, 1))) = uint8(v349)
									v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
									v361 = v355 << (uint(int32(4)) % 32) >> (uint(int32(31)) % 32) & int32(221)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(78))), 0, 1))) = uint8(v361)
									v363 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v363)
									v366 = int32(79) - v19
									v367 = v179 + v366
									v370 = v11 + int32(6)
									v375 = m.G0
									v377 = v375 - int32(32)
									m.G0 = v377
									if l0 == v363 {
										v500 = v363
										if v370 == int32(0) {
											v510 = v363
										} else {
											v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
											v505 = v504 + v500
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
											v510 = v363
										}
									} else {
										v382 = F_IsTLS(m, l0)
										mBase = m.M
										if v382 == int32(0) {
											v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
											v388 = base.B2i32(v385 == int32(254))
										} else {
											v388 = int32(1)
										}
										if v367 == int32(0) {
											v500 = v363
											if v370 == int32(0) {
												v510 = v363
											} else {
												v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
												v505 = v504 + v500
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
												v510 = v363
											}
										} else {
											if v388 == int32(0) {
												v500 = v363
												if v370 == int32(0) {
													v510 = v363
												} else {
													v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
													v505 = v504 + v500
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
													v510 = v363
												}
											} else {
												v393 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v393)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(0)
												switch v393 {
												case 0:
													v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
													v403 = v401 - int32(192)
													if base.Ui32(v403) <= base.Ui32(int32(16)) {
														if int32(1)<<(uint(v403)%32)&int32(69633) != 0 {
														} else {
															if v401 == int32(19) {
															} else {
																v428 = int32(8)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v428)
															}
														}
													} else {
														if v401 == int32(19) {
														} else {
															v428 = int32(8)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v428)
														}
													}
													v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v430)
													v434 = F_IsAtLeastTLSv1_3(m, v377+int32(14))
													mBase = m.M
													if v434 != 0 {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(-1)
														v437 = int32(255)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v437)
														v439 = int32(63479)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v439)
													} else {
														v441 = int32(8)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 22, 1))) = uint8(v441)
													}
												default:
												case 4:
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(-1)
													v408 = int32(255)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v408)
													v410 = int32(63479)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v410)
												case 6:
													v412 = int32(128)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 23, 1))) = uint8(v412)
													v414 = int32(2056)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v414)
													v416 = int32(8)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v416)
												case 9:
													v418 = int32(223)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 1))) = uint8(v418)
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 8))) = int64(-1)
												}
												v445 = int32(2)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))) = uint16(v445)
												v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
												v454 = F_TLSX_Write(m, v447, v367+v445, v377+int32(16), int32(2), v377+int32(30))
												mBase = m.M
												if v454 != 0 {
													v510 = v454
												} else {
													v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
													if v459&int32(16384) != 0 {
														v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 12, 2))) = uint16(v463)
														v467 = F_IsAtLeastTLSv1_3(m, v377+int32(12))
														mBase = m.M
														v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))))
														if v467 != 0 {
															v483 = v468
														} else {
															v470 = int32(5888)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v468)), 0, 2))) = uint16(v470)
															v477 = int32(0)
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+(v468+int32(2))&int32(65535))), 0, 2))) = uint16(v477)
															v483 = v468 + int32(4)
														}
													} else {
														v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))))
														v483 = v462
													}
													if int32(1)&base.B2i32(base.Ui32(v483&int32(65535)) < base.Ui32(int32(3))) != 0 {
														v500 = v483
													} else {
														v490 = v483 - int32(2)
														v491 = int32(8)
														v497 = v490<<(uint(v491)%32) | int32(base.Ui32(v490&int32(65280))>>(uint(v491)%32))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))) = uint16(v497)
														v500 = v483
													}
													if v370 == int32(0) {
														v510 = v363
													} else {
														v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
														v505 = v504 + v500
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
														v510 = v363
													}
												}
											}
										}
									}
									m.G0 = v377 + int32(32)
									if v510 != 0 {
										v529 = v510
										m.G0 = v11 + int32(16)
										return v529
									} else {
										v516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))))
										v519 = F_BuildMsgOrHashOutput(m, l0, v179, v11+int32(8), v366+v516, int32(2))
										mBase = m.M
										v520 = m.ExcPending
										if v520 != 0 {
											return int32(0)
										} else {
											if v519 != 0 {
												v529 = v519
												m.G0 = v11 + int32(16)
												return v529
											} else {
												v521 = int32(3)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v521)
												v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
												if v524&int32(4) != 0 {
													v529 = int32(0)
													m.G0 = v11 + int32(16)
													return v529
												} else {
													v527 = F_SendBuffered(m, l0)
													mBase = m.M
													v528 = m.ExcPending
													if v528 != 0 {
														return int32(0)
													} else {
														v529 = v527
														m.G0 = v11 + int32(16)
														return v529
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
					v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					base.Simd_p_fx993(m, v322, v179)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 43, 1))) = uint8(v21)
					if v21 == int32(0) {
					} else {
						v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						base.MemoryCopy(m, v179+int32(44), v336+int32(84), v21)
					}
					v342 = v179 - v19
					v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(76))), 0, 1))) = uint8(v345)
					v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(77))), 0, 1))) = uint8(v349)
					v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(804))), 0, 4)))
					v361 = v355 << (uint(int32(4)) % 32) >> (uint(int32(31)) % 32) & int32(221)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(78))), 0, 1))) = uint8(v361)
					v363 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))) = uint16(v363)
					v366 = int32(79) - v19
					v367 = v179 + v366
					v370 = v11 + int32(6)
					v375 = m.G0
					v377 = v375 - int32(32)
					m.G0 = v377
					if l0 == v363 {
						v500 = v363
						if v370 == int32(0) {
							v510 = v363
						} else {
							v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
							v505 = v504 + v500
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
							v510 = v363
						}
					} else {
						v382 = F_IsTLS(m, l0)
						mBase = m.M
						if v382 == int32(0) {
							v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
							v388 = base.B2i32(v385 == int32(254))
						} else {
							v388 = int32(1)
						}
						if v367 == int32(0) {
							v500 = v363
							if v370 == int32(0) {
								v510 = v363
							} else {
								v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
								v505 = v504 + v500
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
								v510 = v363
							}
						} else {
							if v388 == int32(0) {
								v500 = v363
								if v370 == int32(0) {
									v510 = v363
								} else {
									v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
									v505 = v504 + v500
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
									v510 = v363
								}
							} else {
								v393 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v393)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(0)
								switch v393 {
								case 0:
									v401 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(817))), 0, 1))))
									v403 = v401 - int32(192)
									if base.Ui32(v403) <= base.Ui32(int32(16)) {
										if int32(1)<<(uint(v403)%32)&int32(69633) != 0 {
										} else {
											if v401 == int32(19) {
											} else {
												v428 = int32(8)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v428)
											}
										}
									} else {
										if v401 == int32(19) {
										} else {
											v428 = int32(8)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v428)
										}
									}
									v430 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 14, 2))) = uint16(v430)
									v434 = F_IsAtLeastTLSv1_3(m, v377+int32(14))
									mBase = m.M
									if v434 != 0 {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(-1)
										v437 = int32(255)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v437)
										v439 = int32(63479)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v439)
									} else {
										v441 = int32(8)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 22, 1))) = uint8(v441)
									}
								default:
								case 4:
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 8))) = int64(-1)
									v408 = int32(255)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 24, 1))) = uint8(v408)
									v410 = int32(63479)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v410)
								case 6:
									v412 = int32(128)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 23, 1))) = uint8(v412)
									v414 = int32(2056)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 21, 2))) = uint16(v414)
									v416 = int32(8)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 1))) = uint8(v416)
								case 9:
									v418 = int32(223)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 16, 1))) = uint8(v418)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 17, 8))) = int64(-1)
								}
								v445 = int32(2)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))) = uint16(v445)
								v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
								v454 = F_TLSX_Write(m, v447, v367+v445, v377+int32(16), int32(2), v377+int32(30))
								mBase = m.M
								if v454 != 0 {
									v510 = v454
								} else {
									v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
									if v459&int32(16384) != 0 {
										v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 12, 2))) = uint16(v463)
										v467 = F_IsAtLeastTLSv1_3(m, v377+int32(12))
										mBase = m.M
										v468 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))))
										if v467 != 0 {
											v483 = v468
										} else {
											v470 = int32(5888)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v468)), 0, 2))) = uint16(v470)
											v477 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+(v468+int32(2))&int32(65535))), 0, 2))) = uint16(v477)
											v483 = v468 + int32(4)
										}
									} else {
										v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 30, 2))))
										v483 = v462
									}
									if int32(1)&base.B2i32(base.Ui32(v483&int32(65535)) < base.Ui32(int32(3))) != 0 {
										v500 = v483
									} else {
										v490 = v483 - int32(2)
										v491 = int32(8)
										v497 = v490<<(uint(v491)%32) | int32(base.Ui32(v490&int32(65280))>>(uint(v491)%32))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 2))) = uint16(v497)
										v500 = v483
									}
									if v370 == int32(0) {
										v510 = v363
									} else {
										v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))))
										v505 = v504 + v500
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 2))) = uint16(v505)
										v510 = v363
									}
								}
							}
						}
					}
					m.G0 = v377 + int32(32)
					if v510 != 0 {
						v529 = v510
						m.G0 = v11 + int32(16)
						return v529
					} else {
						v516 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 2))))
						v519 = F_BuildMsgOrHashOutput(m, l0, v179, v11+int32(8), v366+v516, int32(2))
						mBase = m.M
						v520 = m.ExcPending
						if v520 != 0 {
							return int32(0)
						} else {
							if v519 != 0 {
								v529 = v519
								m.G0 = v11 + int32(16)
								return v529
							} else {
								v521 = int32(3)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v521)
								v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
								if v524&int32(4) != 0 {
									v529 = int32(0)
									m.G0 = v11 + int32(16)
									return v529
								} else {
									v527 = F_SendBuffered(m, l0)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										v529 = v527
										m.G0 = v11 + int32(16)
										return v529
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
func F_SendServerHelloDone(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v10
	if l0 != 0 {
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
		if v13 == int32(0) {
			v22 = v10
		} else {
			v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
			if v16 == int32(0) {
				v22 = v10
			} else {
				v19 = int32(111)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v19
				v22 = v19
			}
		}
	} else {
		v19 = int32(111)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v19
		v22 = v19
	}
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v23)
	v25 = F_CheckAvailableSize(m, l0, v22)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		if v25 != 0 {
			v74 = v25
			m.G0 = v8 + int32(16)
			return v74
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
			v33 = v29 + (v30 + v31)
			if v30 == int32(0) {
			} else {
				v36 = int32(22)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))) = uint8(v36)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 1, 1))) = uint8(v38)
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				if base.Ui32(int32(4)) <= base.Ui32(v40) {
					v44 = int32(3)
				} else {
					v44 = v40
				}
				if v38 != int32(3) {
					v47 = v40
				} else {
					v47 = v44
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2, 1))) = uint8(v47)
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
				if v49&int32(64) != 0 {
				} else {
					v52 = int32(1024)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 3, 2))) = uint16(v52)
				}
			}
			v56 = int32(14)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 5, 4))) = v56
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
			v68 = F_BuildMsgOrHashOutput(m, l0, v33, v8+int32(12), int32(base.Ui32(v60)>>(uint(int32(18))%32))&int32(16)|int32(9), v56)
			mBase = m.M
			v69 = m.ExcPending
			if v69 != 0 {
				return int32(0)
			} else {
				if v68 != 0 {
					v74 = v68
					m.G0 = v8 + int32(16)
					return v74
				} else {
					v70 = int32(8)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 1))) = uint8(v70)
					v72 = F_SendBuffered(m, l0)
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v74 = v72
						m.G0 = v8 + int32(16)
						return v74
					}
				}
			}
		}
	}
}
func F_SetECKeyExternal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	v6 = int32(-1)
	if l0 == int32(0) {
		v170 = v6
		return v170
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		if v9 == int32(0) {
			v170 = v6
			return v170
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
			v20 = v18 - int32(1)
			if base.Ui32(v20) <= base.Ui32(int32(26)) {
				v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20<<(uint(int32(1))%32)+int32(15928232))), 0, 2))))
				v29 = v27
			} else {
				v29 = int32(-1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4)))
			if v35 != 0 {
				v36 = int32(0)
				v38 = v9 + int32(24)
				v40 = int32(-170)
				if v38 == v36 {
					v56 = v40
				} else {
					if v35 == int32(0) {
						v56 = v40
					} else {
						v45 = F_sp_copy(m, v38, v35)
						mBase = m.M
						if v45 != 0 {
							v56 = v45
						} else {
							v50 = F_sp_copy(m, v9+int32(2084), v35+int32(2060))
							mBase = m.M
							if v50 != 0 {
								v56 = v50
							} else {
								v55 = F_sp_copy(m, v9+int32(4144), v35+int32(4120))
								mBase = m.M
								v56 = v55
							}
						}
					}
				}
				if v56 != 0 {
					v162 = v6
					v164 = v36
					v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
					v168 = v165&int32(253) | v164
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
					v170 = v162
					return v170
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v58 = F_ec_point_external_set(m, v57)
					mBase = m.M
					v61 = m.ExcPending
					if v61 != 0 {
						return int32(0)
					} else {
						if v58 != int32(1) {
							v162 = v6
							v164 = v36
							v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							v168 = v165&int32(253) | v164
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
							v170 = v162
							return v170
						} else {
							v65 = int32(2)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
							if v66 != v65 {
								v162 = int32(1)
								v164 = v65
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
								v168 = v165&int32(253) | v164
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
								v170 = v162
								return v170
							} else {
								v69 = int32(0)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v70 == v69 {
									v74 = F_wolfSSL_Malloc(m, int32(2068))
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 == int32(0) {
											v151 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
											v162 = int32(-1)
											v164 = v151
											v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v168 = v165&int32(253) | v164
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
											v170 = v162
											return v170
										} else {
											v78 = int32(0)
											base.MemoryFill(m, v74, v78, int32(2068))
											v82 = v74 + int32(8)
											if v82 == v78 {
											} else {
												v86 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(v86)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v86
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v86)
												v92 = int32(513)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 2))) = uint16(v92)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v82
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v74
											v98 = v74
											v99 = v74
											v101 = v9 + int32(6208)
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
											v103 = int32(0)
											v112 = base.B2i32(v101 == v103) | base.B2i32(v102 == v103)
											if v112 != 0 {
												v113 = int32(-98)
											} else {
												v113 = v103
											}
											v115 = base.B2i32(v101 == v102)
											if v101 == v102 {
												v116 = v113
											} else {
												v116 = int32(-98)
											}
											if v101 == v102 {
												v140 = v116
											} else {
												if v112 != 0 {
													v140 = v116
												} else {
													v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
													v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))))
													if base.Ui32(v119) < base.Ui32(v118) {
														v140 = int32(-98)
													} else {
														if v118 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = int32(0)
														} else {
															v126 = v118 << (uint(int32(2)) % 32)
															if v126 == int32(0) {
															} else {
																base.MemoryCopy(m, v102+int32(8), v9+int32(6216), v126)
															}
														}
														v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v135)
														v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v137)
														v140 = int32(0)
													}
												}
											}
											if v99 == int32(0) {
												if v140 == int32(0) {
													v162 = int32(1)
													v164 = v65
												} else {
													v162 = int32(-1)
													v164 = int32(0)
												}
												v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
												v168 = v165&int32(253) | v164
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
												v170 = v162
												return v170
											} else {
												if v140 == int32(0) {
													if v140 == int32(0) {
														v162 = int32(1)
														v164 = v65
													} else {
														v162 = int32(-1)
														v164 = int32(0)
													}
													v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
													v168 = v165&int32(253) | v164
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
													v170 = v162
													return v170
												} else {
													v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
													F_wolfSSL_Free(m, v99)
													mBase = m.M
													v148 = m.ExcPending
													if v148 != 0 {
														return int32(0)
													} else {
														v151 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
														v162 = int32(-1)
														v164 = v151
														v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
														v168 = v165&int32(253) | v164
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
														v170 = v162
														return v170
													}
												}
											}
										}
									}
								} else {
									v98 = v70
									v99 = v69
									v101 = v9 + int32(6208)
									v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
									v103 = int32(0)
									v112 = base.B2i32(v101 == v103) | base.B2i32(v102 == v103)
									if v112 != 0 {
										v113 = int32(-98)
									} else {
										v113 = v103
									}
									v115 = base.B2i32(v101 == v102)
									if v101 == v102 {
										v116 = v113
									} else {
										v116 = int32(-98)
									}
									if v101 == v102 {
										v140 = v116
									} else {
										if v112 != 0 {
											v140 = v116
										} else {
											v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
											v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))))
											if base.Ui32(v119) < base.Ui32(v118) {
												v140 = int32(-98)
											} else {
												if v118 == int32(0) {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = int32(0)
												} else {
													v126 = v118 << (uint(int32(2)) % 32)
													if v126 == int32(0) {
													} else {
														base.MemoryCopy(m, v102+int32(8), v9+int32(6216), v126)
													}
												}
												v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v135)
												v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v137)
												v140 = int32(0)
											}
										}
									}
									if v99 == int32(0) {
										if v140 == int32(0) {
											v162 = int32(1)
											v164 = v65
										} else {
											v162 = int32(-1)
											v164 = int32(0)
										}
										v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
										v168 = v165&int32(253) | v164
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
										v170 = v162
										return v170
									} else {
										if v140 == int32(0) {
											if v140 == int32(0) {
												v162 = int32(1)
												v164 = v65
											} else {
												v162 = int32(-1)
												v164 = int32(0)
											}
											v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v168 = v165&int32(253) | v164
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
											v170 = v162
											return v170
										} else {
											v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
											F_wolfSSL_Free(m, v99)
											mBase = m.M
											v148 = m.ExcPending
											if v148 != 0 {
												return int32(0)
											} else {
												v151 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
												v162 = int32(-1)
												v164 = v151
												v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
												v168 = v165&int32(253) | v164
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
												v170 = v162
												return v170
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				v65 = int32(2)
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
				if v66 != v65 {
					v162 = int32(1)
					v164 = v65
					v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
					v168 = v165&int32(253) | v164
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
					v170 = v162
					return v170
				} else {
					v69 = int32(0)
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v70 == v69 {
						v74 = F_wolfSSL_Malloc(m, int32(2068))
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 == int32(0) {
								v151 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
								v162 = int32(-1)
								v164 = v151
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
								v168 = v165&int32(253) | v164
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
								v170 = v162
								return v170
							} else {
								v78 = int32(0)
								base.MemoryFill(m, v74, v78, int32(2068))
								v82 = v74 + int32(8)
								if v82 == v78 {
								} else {
									v86 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))) = uint16(v86)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 4))) = v86
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 1))) = uint8(v86)
									v92 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 2))) = uint16(v92)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v82
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v74
								v98 = v74
								v99 = v74
								v101 = v9 + int32(6208)
								v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
								v103 = int32(0)
								v112 = base.B2i32(v101 == v103) | base.B2i32(v102 == v103)
								if v112 != 0 {
									v113 = int32(-98)
								} else {
									v113 = v103
								}
								v115 = base.B2i32(v101 == v102)
								if v101 == v102 {
									v116 = v113
								} else {
									v116 = int32(-98)
								}
								if v101 == v102 {
									v140 = v116
								} else {
									if v112 != 0 {
										v140 = v116
									} else {
										v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
										v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))))
										if base.Ui32(v119) < base.Ui32(v118) {
											v140 = int32(-98)
										} else {
											if v118 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = int32(0)
											} else {
												v126 = v118 << (uint(int32(2)) % 32)
												if v126 == int32(0) {
												} else {
													base.MemoryCopy(m, v102+int32(8), v9+int32(6216), v126)
												}
											}
											v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v135)
											v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v137)
											v140 = int32(0)
										}
									}
								}
								if v99 == int32(0) {
									if v140 == int32(0) {
										v162 = int32(1)
										v164 = v65
									} else {
										v162 = int32(-1)
										v164 = int32(0)
									}
									v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
									v168 = v165&int32(253) | v164
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
									v170 = v162
									return v170
								} else {
									if v140 == int32(0) {
										if v140 == int32(0) {
											v162 = int32(1)
											v164 = v65
										} else {
											v162 = int32(-1)
											v164 = int32(0)
										}
										v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
										v168 = v165&int32(253) | v164
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
										v170 = v162
										return v170
									} else {
										v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
										F_wolfSSL_Free(m, v99)
										mBase = m.M
										v148 = m.ExcPending
										if v148 != 0 {
											return int32(0)
										} else {
											v151 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
											v162 = int32(-1)
											v164 = v151
											v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
											v168 = v165&int32(253) | v164
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
											v170 = v162
											return v170
										}
									}
								}
							}
						}
					} else {
						v98 = v70
						v99 = v69
						v101 = v9 + int32(6208)
						v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
						v103 = int32(0)
						v112 = base.B2i32(v101 == v103) | base.B2i32(v102 == v103)
						if v112 != 0 {
							v113 = int32(-98)
						} else {
							v113 = v103
						}
						v115 = base.B2i32(v101 == v102)
						if v101 == v102 {
							v116 = v113
						} else {
							v116 = int32(-98)
						}
						if v101 == v102 {
							v140 = v116
						} else {
							if v112 != 0 {
								v140 = v116
							} else {
								v118 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
								v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))))
								if base.Ui32(v119) < base.Ui32(v118) {
									v140 = int32(-98)
								} else {
									if v118 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = int32(0)
									} else {
										v126 = v118 << (uint(int32(2)) % 32)
										if v126 == int32(0) {
										} else {
											base.MemoryCopy(m, v102+int32(8), v9+int32(6216), v126)
										}
									}
									v135 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v135)
									v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v137)
									v140 = int32(0)
								}
							}
						}
						if v99 == int32(0) {
							if v140 == int32(0) {
								v162 = int32(1)
								v164 = v65
							} else {
								v162 = int32(-1)
								v164 = int32(0)
							}
							v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
							v168 = v165&int32(253) | v164
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
							v170 = v162
							return v170
						} else {
							if v140 == int32(0) {
								if v140 == int32(0) {
									v162 = int32(1)
									v164 = v65
								} else {
									v162 = int32(-1)
									v164 = int32(0)
								}
								v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
								v168 = v165&int32(253) | v164
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
								v170 = v162
								return v170
							} else {
								v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
								F_wolfSSL_Free(m, v99)
								mBase = m.M
								v148 = m.ExcPending
								if v148 != 0 {
									return int32(0)
								} else {
									v151 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v151
									v162 = int32(-1)
									v164 = v151
									v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
									v168 = v165&int32(253) | v164
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v168)
									v170 = v162
									return v170
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_SetHeader(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	v1 = l0
	v2 = l1
	v5 = int32(0)
	if l2 == v5 {
		v8 = int32(1)
		if base.Ui32(v2) < base.Ui32(int32(128)) {
			v59 = v8
		} else {
			if l3 != 0 {
				v59 = v8
			} else {
				v20 = v8
				v21 = v5
				if base.Ui32(int32(16777215)) < base.Ui32(v2) {
					v33 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v2) {
						v33 = int32(3)
					} else {
						if base.Ui32(v2) < base.Ui32(int32(256)) {
							v32 = int32(1)
						} else {
							v32 = int32(2)
						}
						v33 = v32
					}
				}
				if l2 != 0 {
					v35 = v33 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v35)
					v37 = v20
					v40 = v33
					for {
						v43 = int32(255)
						v49 = int32(base.Ui32(v2) >> (uint(v40&v43<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v21)), 0, 1))) = uint8(v49)
						v51 = int32(1)
						v52 = v37 + v51
						v54 = v40 - v51
						if v54&v43 != 0 {
							v37 = v52
							v40 = v54
							continue
						} else {
							break
						}
						break
					}
					v59 = v52
				} else {
					v59 = v33 + int32(1)
				}
			}
		}
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1)
		v12 = int32(1)
		v14 = l2 + v12
		if l3 != 0 {
			v15 = int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v15)
			v59 = v12
		} else {
			if base.Ui32(int32(127)) < base.Ui32(v2) {
				v20 = v12
				v21 = v14
				if base.Ui32(int32(16777215)) < base.Ui32(v2) {
					v33 = int32(4)
				} else {
					if base.Ui32(int32(65535)) < base.Ui32(v2) {
						v33 = int32(3)
					} else {
						if base.Ui32(v2) < base.Ui32(int32(256)) {
							v32 = int32(1)
						} else {
							v32 = int32(2)
						}
						v33 = v32
					}
				}
				if l2 != 0 {
					v35 = v33 | int32(128)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v35)
					v37 = v20
					v40 = v33
					for {
						v43 = int32(255)
						v49 = int32(base.Ui32(v2) >> (uint(v40&v43<<(uint(int32(3))%32)-int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v21)), 0, 1))) = uint8(v49)
						v51 = int32(1)
						v52 = v37 + v51
						v54 = v40 - v51
						if v54&v43 != 0 {
							v37 = v52
							v40 = v54
							continue
						} else {
							break
						}
						break
					}
					v59 = v52
				} else {
					v59 = v33 + int32(1)
				}
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))) = uint8(v2)
				v59 = v12
			}
		}
	}
	return v59 + int32(1)
}
func F_SetLengthEx(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	v1 = l0
	if l2 != 0 {
		if l1 == int32(0) {
			v59 = int32(1)
			return v59
		} else {
			v8 = int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v8)
			return int32(1)
		}
	} else {
		if base.Ui32(v1) <= base.Ui32(int32(127)) {
			if l1 == int32(0) {
				v59 = int32(1)
				return v59
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v1)
				return int32(1)
			}
		} else {
			if base.Ui32(int32(16777215)) < base.Ui32(v1) {
				v31 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v1) {
					v31 = int32(3)
				} else {
					if base.Ui32(v1) < base.Ui32(int32(256)) {
						v30 = int32(1)
					} else {
						v30 = int32(2)
					}
					v31 = v30
				}
			}
			if l1 == int32(0) {
				return v31 + int32(1)
			} else {
				v35 = v31 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v35)
				v40 = int32(1)
				v41 = v31
				for {
					v43 = int32(255)
					v49 = int32(base.Ui32(v1) >> (uint(v41&v43<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v40)), 0, 1))) = uint8(v49)
					v51 = int32(1)
					v52 = v40 + v51
					v54 = v41 - v51
					if v54&v43 != 0 {
						v40 = v52
						v41 = v54
						continue
					} else {
						break
					}
					break
				}
				v59 = v52
				return v59
			}
		}
	}
}
func F_SetSSL_CTX(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v558 int32
	_ = v558
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v640 int32
	_ = v640
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v866 int32
	_ = v866
	var v868 int64
	_ = v868
	var v870 int64
	_ = v870
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v910 int32
	_ = v910
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1015 int32
	_ = v1015
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1052 int32
	_ = v1052
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1081 int32
	_ = v1081
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(-173)
	if l0 == int32(0) {
		v1081 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v1081
L2:
	;
	if l1 == int32(0) {
		v1081 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	F_wolfSSL_CTX_free(m, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v27 = m.G0
	v28 = int32(16)
	v29 = v27 - v28
	m.G0 = v29
	F_wolfSSL_RefWithMutexInc(m, l1+int32(4), v29+int32(12))
	mBase = m.M
	m.G0 = v29 + v28
	v39 = int32(1)
	goto L9
L7:
	;
	return int32(0)
L8:
	;
	goto L6
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 1))))
	if v41&int32(14) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4))) = v52
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 129, 1))))
	v58 = int32(6)
	v62 = v54&int32(-2) | int32(base.Ui32(v57)>>(uint(v58)%32))&int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v62
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 129, 1))))
	v71 = v62&int32(-3) | int32(base.Ui32(v66)>>(uint(v58)%32))&int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v71
	v74 = v51 & int32(255)
	switch v74 - int32(3) {
	case 0:
		goto L21
	case 1:
		goto L22
	default:
		goto L20
	}
L11:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v51 = v44
	goto L10
L12:
	;
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))) = uint16(v46)
	v51 = int32(base.Ui32(v46) >> (uint(int32(8)) % 32))
	goto L10
L14:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v144&int32(255)) < base.Ui32(v146) {
		goto L48
	} else {
		goto L49
	}
L15:
	;
	if v52&int32(4096) != 0 {
		goto L45
	} else {
		goto L46
	}
L16:
	;
	if v52&int32(8192) == int32(0) {
		goto L39
	} else {
		goto L40
	}
L17:
	;
	v116 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v116)
	v119 = v71 & int32(-1048577)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v119
	v122 = v119
	goto L16
L18:
	;
	switch v51 & int32(255) {
	case 0:
		v139 = v71
		goto L15
	case 1:
		v122 = v71
		goto L16
	default:
		v144 = v51
		v145 = v71
		goto L14
	}
L19:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 3, 1))))
	if v112 != 0 {
		goto L17
	} else {
		goto L38
	}
L20:
	;
	if v74 != int32(2) {
		goto L18
	} else {
		goto L36
	}
L21:
	;
	if v52&int32(134217728) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	if v52&int32(536870912) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v144 = int32(4)
	v145 = v71
	goto L14
L24:
	;
	goto L25
L25:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 3, 1))))
	if v83 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v1081 = int32(-326)
	goto L1
L27:
	;
	goto L28
L28:
	;
	v87 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v87)
	goto L21
L29:
	;
	v144 = int32(3)
	v145 = v71
	goto L14
L30:
	;
	goto L31
L31:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 3, 1))))
	if v95 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v1081 = int32(-326)
	goto L1
L33:
	;
	goto L34
L34:
	;
	v99 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v99)
	if v52&int32(67108864) != 0 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	v144 = v99
	v145 = v71
	goto L14
L36:
	;
	if v52&int32(67108864) == int32(0) {
		goto L18
	} else {
		goto L37
	}
L37:
	;
	goto L19
L38:
	;
	v1081 = int32(-326)
	goto L1
L39:
	;
	v144 = int32(1)
	v145 = v122
	goto L14
L40:
	;
	goto L41
L41:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 3, 1))))
	if v129 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v1081 = int32(-326)
	goto L1
L43:
	;
	goto L44
L44:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v133)
	v136 = v122 & int32(-1572865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v136
	v139 = v136
	goto L15
L45:
	;
	v1081 = int32(-326)
	goto L1
L46:
	;
	goto L47
L47:
	;
	v144 = int32(0)
	v145 = v139
	goto L14
L48:
	;
	v1081 = int32(-326)
	goto L1
L49:
	;
	goto L50
L50:
	;
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))) = uint16(v151)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v153
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4))) = v155
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4))) = v157
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4))) = v159
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 2, 1))))
	if v165 == int32(3) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v168 = v21
	goto L53
L52:
	;
	v168 = int32(0)
	goto L53
L53:
	;
	if v168 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v177 = v145&int32(-769) | v165&int32(3)<<(uint(int32(8))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v180 = v179
	v181 = v177
	goto L56
L55:
	;
	v180 = v164
	v181 = v145
	goto L56
L56:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 3, 1))))
	v185 = int32(1)
	v189 = v181&int32(-16385) | v184&v185<<(uint(int32(14))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v189
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))) = uint8(v191)
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v200 = v193<<(uint(int32(18))%32)&int32(268435456) | v189&int32(-268435457)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v200
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v208 = int32(base.Ui32(v204)>>(uint(int32(12))%32)) & v185
	v211 = v200&int32(-1073741825) | v208<<(uint(int32(30))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v211
	if v208 == int32(0) {
		v701 = v211
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v703 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v704 = int32(18)
	v710 = v703<<(uint(v704)%32)&int32(-2147483648) | v701&int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v710
	v712 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v719 = v712<<(uint(v704)%32)&int32(536870912) | v710&int32(-536870913)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v719
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v722 = int32(-2)
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 127, 1))))
	v725 = int32(1)
	v727 = v721&v722 | v724&v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v727
	v731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v732 = int32(13)
	v734 = int32(2)
	v736 = v727&int32(-3) | int32(base.Ui32(v731)>>(uint(v732)%32))&v734
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v736
	v740 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v745 = v736&int32(-5) | int32(base.Ui32(v740)>>(uint(v732)%32))&int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v745
	v747 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 130, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 836, 2))) = uint16(v747)
	v749 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 838, 2))) = uint16(v749)
	v751 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 134, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 842, 2))) = uint16(v751)
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 925, 1))) = uint8(v753)
	v755 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 138, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))) = uint16(v755)
	v757 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 846, 1))) = uint8(v757)
	v761 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v764 = v719&int32(-17) | v761&int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v764
	v768 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v771 = v764&int32(-33) | v768&int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v771
	v775 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v778 = v771&int32(-65) | v775&int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v778
	v780 = int32(-129)
	v782 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v783 = int32(128)
	v785 = v778&v780 | v782&v783
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v785
	v787 = int32(-1025)
	v789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v790 = int32(10)
	v792 = int32(1024)
	v794 = v785&v787 | v789<<(uint(v790)%32)&v792
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v794
	v798 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v803 = v794&int32(-2049) | v798<<(uint(v790)%32)&int32(2048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v803
	v807 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v812 = v803&int32(-4097) | v807<<(uint(v790)%32)&int32(4096)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v812
	v816 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v821 = v812&int32(-8193) | v816<<(uint(v790)%32)&int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v821
	v825 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 125, 2))))
	v826 = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v821&int32(-13) | int32(base.Ui32(v825)>>(uint(v826)%32))&int32(12)
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 127, 1))))
	v839 = v745&v780 | v834<<(uint(v826)%32)&v783
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v839
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 127, 1))))
	v848 = v841<<(uint(int32(5))%32)&int32(256) | v839&int32(-257)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v848
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 127, 1))))
	v857 = v848&v787 | v852<<(uint(v826)%32)&v792
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v857
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 129, 1))))
	v866 = v857&int32(-33554433) | v861<<(uint(int32(21))%32)&int32(33554432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v866
	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 8))) = v868
	v870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 8))) = v870
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4))) = v872
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4))) = v874
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 4))) = v876
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = v878
	v880 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v880)
	v882 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))))
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 93, 1))))
	v888 = v882&v722 | v885&v725
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v888)
	v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 93, 1))))
	v895 = v888&int32(253) | v892&v734
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 393, 1))) = uint8(v895)
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v897
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4))) = v899
	if v701&int32(768) == int32(0) {
		v919 = int32(8388608)
		goto L178
	} else {
		goto L179
	}
L58:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v215 == int32(0) {
		v701 = v211
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v218 == int32(0) {
		v701 = v211
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v221 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v224 = F_AllocateSuites(m, l0)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L7
	} else {
		goto L64
	}
L62:
	;
	v229 = v221
	v230 = v211
	goto L63
L63:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 14, 2))) = uint16(v234)
	v237 = v14 + int32(14)
	v240 = int32(1)
	v245 = int32(base.Ui32(v230)>>(uint(int32(30))%32)) & v240
	v247 = int32(base.Ui32(v230) >> (uint(int32(31)) % 32))
	v251 = int32(base.Ui32(v230)>>(uint(int32(29))%32)) & v240
	if v229 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L64:
	;
	if v224 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v1081 = int32(-125)
	goto L1
L66:
	;
	goto L67
L67:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v229 = v228
	v230 = v227
	goto L63
L68:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v701 = v699
	goto L57
L69:
	;
	goto L68
L70:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 348, 1))))
	if v270&int32(1) != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 1))))
	v274 = int32(3)
	v275 = base.B2i32(v273 == v274)
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 1, 1))))
	v279 = v275 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v276))
	if base.B2i32(base.Ui32(v274) < base.Ui32(v276))&v275 != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v306 = int32(0)
	v315 = base.B2i32(v251 != v306) & v279
	if v315 == v306 {
		v334 = v305
		v337 = v306
		goto L79
	} else {
		goto L80
	}
L73:
	;
	v283 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 4, 2))) = uint16(v283)
	goto L76
L74:
	;
	goto L75
L75:
	;
	v303 = int32(1)
	v305 = int32(0)
	goto L72
L76:
	;
	v290 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 6, 2))) = uint16(v290)
	goto L78
L78:
	;
	v295 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(8))), 0, 2))) = uint16(v295)
	v303 = int32(1)
	v305 = int32(6)
	goto L72
L79:
	;
	v338 = int32(0)
	v340 = base.B2i32(int32(base.Ui32(v230)>>(uint(int32(28))%32))&v240 != v338) & (base.B2i32(v231&v240 == v306) | base.B2i32(int32(base.Ui32(v230)>>(uint(int32(8))%32))&int32(3) != v306))
	v344 = (v340 | base.B2i32(v247 != v338)) & v279
	if v344 == v338 {
		v360 = v334
		v362 = v306
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v319 = v229 + int32(4)
	v321 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319+v305)), 0, 2))) = uint16(v321)
	v324 = v305 + int32(2)
	if v303 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v334 = v324
	v337 = int32(0)
	goto L79
L82:
	;
	goto L83
L83:
	;
	v329 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v319)), 0, 2))) = uint16(v329)
	v334 = v305 + int32(4)
	v337 = int32(1)
	goto L79
L84:
	;
	v363 = v279 & v340
	v364 = int32(0)
	v369 = v340 & (base.B2i32(v245 != v364) & v279)
	if v369 == v364 {
		v388 = v360
		v391 = v364
		goto L89
	} else {
		goto L90
	}
L85:
	;
	v348 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v334)), 4, 2))) = uint16(v348)
	v351 = v334 + int32(2)
	if v303 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v360 = v351
	v362 = v306
	goto L84
L87:
	;
	goto L88
L88:
	;
	v355 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v351)), 4, 2))) = uint16(v355)
	v360 = v334 + int32(4)
	v362 = int32(1)
	goto L84
L89:
	;
	v394 = int32(1) & v363
	if v394 == int32(0) {
		v412 = v388
		v414 = v364
		goto L94
	} else {
		goto L95
	}
L90:
	;
	v373 = v229 + int32(4)
	v375 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+v360)), 0, 2))) = uint16(v375)
	v378 = v360 + int32(2)
	if v303 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v388 = v378
	v391 = int32(0)
	goto L89
L92:
	;
	goto L93
L93:
	;
	v383 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+v373)), 0, 2))) = uint16(v383)
	v388 = v360 + int32(4)
	v391 = int32(1)
	goto L89
L94:
	;
	if v315 != 0 {
		goto L99
	} else {
		goto L100
	}
L95:
	;
	v398 = v229 + int32(4)
	v400 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+v388)), 0, 2))) = uint16(v400)
	v403 = v388 + int32(2)
	if v303 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v412 = v403
	v414 = v364
	goto L94
L97:
	;
	goto L98
L98:
	;
	v407 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v398)), 0, 2))) = uint16(v407)
	v412 = v388 + int32(4)
	v414 = int32(1)
	goto L94
L99:
	;
	v417 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v412)), 4, 2))) = uint16(v417)
	v421 = v412 + int32(2)
	goto L101
L100:
	;
	v421 = v412
	goto L101
L101:
	;
	if v344 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v423 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v421)), 4, 2))) = uint16(v423)
	v427 = v421 + int32(2)
	goto L104
L103:
	;
	v427 = v421
	goto L104
L104:
	;
	if v363 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v429 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v427)), 4, 2))) = uint16(v429)
	v433 = v427 + int32(2)
	goto L107
L106:
	;
	v433 = v427
	goto L107
L107:
	;
	if v362 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v435 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v433)), 4, 2))) = uint16(v435)
	v439 = v433 + int32(2)
	goto L110
L109:
	;
	v439 = v433
	goto L110
L110:
	;
	if v337 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v441 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v439)), 4, 2))) = uint16(v441)
	v445 = v439 + int32(2)
	goto L113
L112:
	;
	v445 = v439
	goto L113
L113:
	;
	if v344 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v449 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v445)), 4, 2))) = uint16(v449)
	v453 = v445 + int32(2)
	goto L116
L115:
	;
	v453 = v445
	goto L116
L116:
	;
	v454 = base.B2i32(v276 != int32(0)) & v275
	if v315 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v456 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v453)), 4, 2))) = uint16(v456)
	v460 = v453 + int32(2)
	goto L119
L118:
	;
	v460 = v453
	goto L119
L119:
	;
	v463 = base.B2i32(v251 != int32(0)) & v454
	v466 = v463 & int32(1)
	if v466 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v468 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v460)), 4, 2))) = uint16(v468)
	v472 = v460 + int32(2)
	goto L122
L121:
	;
	v472 = v460
	goto L122
L122:
	;
	goto L124
L123:
	;
	if v466 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	if v303&v463 == int32(0) {
		v483 = v472
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v479 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v472)), 4, 2))) = uint16(v479)
	v483 = v472 + int32(2)
	goto L123
L126:
	;
	v487 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v483&int32(65535))), 4, 2))) = uint16(v487)
	v491 = v483 + int32(2)
	goto L128
L127:
	;
	v491 = v483
	goto L128
L128:
	;
	v495 = (v340 | base.B2i32(v247 != int32(0))) & v454
	v498 = v495 & int32(1)
	if v498 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v502 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v491&int32(65535))), 4, 2))) = uint16(v502)
	v506 = v491 + int32(2)
	goto L131
L130:
	;
	v506 = v491
	goto L131
L131:
	;
	goto L133
L132:
	;
	if v498 != 0 {
		goto L135
	} else {
		goto L136
	}
L133:
	;
	if v495&v303 == int32(0) {
		v519 = v506
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v515 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v506&int32(65535))), 4, 2))) = uint16(v515)
	v519 = v506 + int32(2)
	goto L132
L135:
	;
	v523 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v519&int32(65535))), 4, 2))) = uint16(v523)
	v527 = v519 + int32(2)
	goto L137
L136:
	;
	v527 = v519
	goto L137
L137:
	;
	if v369 != 0 {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v531 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v527&int32(65535))), 4, 2))) = uint16(v531)
	v535 = v527 + int32(2)
	goto L140
L139:
	;
	v535 = v527
	goto L140
L140:
	;
	if v391 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v539 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v535&int32(65535))), 4, 2))) = uint16(v539)
	v543 = v535 + int32(2)
	goto L143
L142:
	;
	v543 = v535
	goto L143
L143:
	;
	v547 = v340 & (base.B2i32(v245 != int32(0)) & v454)
	v550 = v547 & int32(1)
	if v550 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v554 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v543&int32(65535))), 4, 2))) = uint16(v554)
	v558 = v543 + int32(2)
	goto L146
L145:
	;
	v558 = v543
	goto L146
L146:
	;
	goto L148
L147:
	;
	if v550 != 0 {
		goto L150
	} else {
		goto L151
	}
L148:
	;
	if v547&v303 == int32(0) {
		v571 = v558
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v567 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v558&int32(65535))), 4, 2))) = uint16(v567)
	v571 = v558 + int32(2)
	goto L147
L150:
	;
	v575 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v571&int32(65535))), 4, 2))) = uint16(v575)
	v579 = v571 + int32(2)
	goto L152
L151:
	;
	v579 = v571
	goto L152
L152:
	;
	if v394 != 0 {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v583 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v579&int32(65535))), 4, 2))) = uint16(v583)
	v587 = v579 + int32(2)
	goto L155
L154:
	;
	v587 = v579
	goto L155
L155:
	;
	if v414 != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v592 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v587&int32(65535))), 4, 2))) = uint16(v592)
	v596 = v587 + int32(2)
	goto L158
L157:
	;
	v596 = v587
	goto L158
L158:
	;
	v599 = int32(1) & (v340 & v454)
	goto L160
L159:
	;
	goto L163
L160:
	;
	if v599 == int32(0) {
		v611 = v596
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v607 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v596&int32(65535))), 4, 2))) = uint16(v607)
	v611 = v596 + int32(2)
	goto L159
L162:
	;
	if v315 != 0 {
		goto L165
	} else {
		goto L166
	}
L163:
	;
	if v599&v303 == int32(0) {
		v624 = v611
		goto L162
	} else {
		goto L164
	}
L164:
	;
	v620 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v611&int32(65535))), 4, 2))) = uint16(v620)
	v624 = v611 + int32(2)
	goto L162
L165:
	;
	v628 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v624&int32(65535))), 4, 2))) = uint16(v628)
	v632 = v624 + int32(2)
	goto L167
L166:
	;
	v632 = v624
	goto L167
L167:
	;
	if v344 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v632&int32(65535))), 4, 4))) = int32(365695948)
	v640 = v632 + int32(4)
	goto L170
L169:
	;
	v640 = v632
	goto L170
L170:
	;
	goto L172
L171:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 2))) = uint16(v655)
	v657 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 2, 2))))
	if v657 != 0 {
		goto L69
	} else {
		goto L174
	}
L172:
	;
	if int32(1)&v340 == int32(0) {
		v655 = v640
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v651 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v640&int32(65535))), 4, 2))) = uint16(v651)
	v655 = v640 + int32(2)
	goto L171
L174:
	;
	v658 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 312, 2))) = uint16(v658)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 304, 8))) = int64(216739047832617734)
	if v279 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 314, 8))) = int64(722833272295917064)
	v670 = int32(22)
	goto L177
L176:
	;
	v670 = int32(10)
	goto L177
L177:
	;
	v671 = v670 + (v229 + int32(304))
	v672 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 8, 2))) = uint16(v672)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 8))) = int64(72903135676662022)
	v677 = v670 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 2, 2))) = uint16(v677)
	goto L69
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v919 | v866&int32(-8388609)
	if l2 != 0 {
		v1058 = v39
		goto L181
	} else {
		goto L182
	}
L179:
	;
	v910 = (v880 - int32(9)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v910) {
		v919 = int32(0)
		goto L178
	} else {
		goto L180
	}
L180:
	;
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910<<(uint(int32(2))%32)+int32(15919408))), 0, 4)))
	v919 = v917
	goto L178
L181:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 140, 4)))
	if v1059 != 0 {
		goto L216
	} else {
		goto L217
	}
L182:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v924 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v937 = int32(768)
	if v936&v937 == v937 {
		v1058 = v39
		goto L181
	} else {
		goto L188
	}
L184:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	if v927 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	base.MemoryFill(m, v924, int32(0), int32(350))
	goto L183
L186:
	;
	goto L187
L187:
	;
	base.MemoryCopy(m, v924, v927, int32(350))
	goto L183
L188:
	;
	v949 = m.G0
	v951 = v949 - int32(16)
	m.G0 = v951
	if l0 == int32(0) {
		v1052 = int32(-173)
		goto L190
	} else {
		goto L191
	}
L189:
	;
	v1058 = v1052
	goto L181
L190:
	;
	m.G0 = v951 + int32(16)
	goto L189
L191:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 80, 4)))
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v959&int32(768) == int32(0) {
		v978 = int32(8388608)
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v978 | v979&int32(-8388609)
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v984 != 0 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	v965 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
	v969 = (v965 - int32(9)) & int32(255)
	if base.Ui32(int32(8)) < base.Ui32(v969) {
		v978 = int32(0)
		goto L192
	} else {
		goto L194
	}
L194:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969<<(uint(int32(2))%32)+int32(15919408))), 0, 4)))
	v978 = v976
	goto L192
L195:
	;
	v985 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 8, 2))) = uint16(v985)
	v987 = int32(1)
	v988 = v979 & v987
	v990 = int32(base.Ui32(v959) >> (uint(int32(31)) % 32))
	v994 = int32(base.Ui32(v959)>>(uint(int32(29))%32)) & v987
	v998 = int32(base.Ui32(v959)>>(uint(int32(8))%32)) & int32(3)
	if v998 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L196:
	;
	v1026 = v959
	goto L197
L197:
	;
	if v957 != 0 {
		goto L202
	} else {
		goto L203
	}
L198:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v1026 = v1025
	goto L197
L199:
	;
	v1001 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 4, 2))) = uint16(v1001)
	v1005 = int32(1)
	F_InitSuites(m, v984, v951+int32(4), l0, v1005, l0, int32(base.Ui32(v959)>>(uint(int32(30))%32))&v1005, v990, v994, v1005, v988, l0, l0, v1005, v1005, l0, int32(0))
	mBase = m.M
	goto L198
L200:
	;
	goto L201
L201:
	;
	v1015 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 8, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951)), 6, 2))) = uint16(v1015)
	v1019 = int32(1)
	F_InitSuites(m, v984, v951+int32(6), l0, v1019, l0, v1019, v990, v994, v1019, v988, l0, l0, v1019, v1019, l0, v998)
	mBase = m.M
	goto L198
L202:
	;
	v1052 = int32(1)
	goto L190
L203:
	;
	if v1026&int32(768) != 0 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v1033 != 0 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v1038 != 0 {
		goto L211
	} else {
		goto L212
	}
L206:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	if v1034 != 0 {
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 80, 4)))
	if v1036 != 0 {
		goto L205
	} else {
		goto L210
	}
L209:
	;
	goto L208
L210:
	;
	v1052 = int32(-317)
	goto L190
L211:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 4)))
	if v1039 != 0 {
		goto L202
	} else {
		goto L214
	}
L212:
	;
	goto L213
L213:
	;
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 80, 4)))
	if v1041 != 0 {
		goto L202
	} else {
		goto L215
	}
L214:
	;
	goto L213
L215:
	;
	v1052 = int32(-317)
	goto L190
L216:
	;
	v1060 = F_wolfSSL_set_options(m, l0, v1059)
	mBase = m.M
	v1061 = m.ExcPending
	if v1061 != 0 {
		goto L7
	} else {
		goto L219
	}
L217:
	;
	goto L218
L218:
	;
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 332, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 916, 1))) = uint8(v1064)
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v1066 != int32(716) {
		goto L221
	} else {
		goto L222
	}
L219:
	;
	if v1060 == int32(0) {
		v1081 = v16
		goto L1
	} else {
		goto L220
	}
L220:
	;
	goto L218
L221:
	;
	v1069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v1069
	goto L223
L222:
	;
	goto L223
L223:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v1071 != int32(717) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v1074
	goto L226
L225:
	;
	goto L226
L226:
	;
	v1076 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 1))) = uint8(v1076)
	v1081 = v1058
	goto L1
}
func F_SetupSession(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 2))) = uint16(v12)
	v15 = l0 + int32(494)
	v17 = v9 + int32(14)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	v19 = int32(3)
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1, 1))))
	if base.B2i32(v18 == v19)&base.B2i32(base.Ui32(v19) < base.Ui32(v21)) != 0 {
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v25 == int32(0) {
		} else {
			v29 = v11 + int32(68)
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 1))))
			if v30&int32(1) == int32(0) {
				base.Simd_p_fx118(m, v25, v29)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 1))))
				v54 = v44
			} else {
				base.Simd_p_fx116(m, v11, v29)
				v54 = int32(32)
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 1))) = uint8(v54)
		}
	}
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v59 = int32(3)
	v60 = v58 & v59
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 56, 1))) = uint8(v60)
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 2))) = uint16(v62)
	v65 = v9 + int32(12)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	if base.B2i32(v66 == v59)&base.B2i32(base.Ui32(v59) < base.Ui32(v69)) != 0 {
	} else {
		v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		if v73 == int32(0) {
		} else {
			base.Simd_p_fx995(m, v73, v11)
		}
	}
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 10, 2))) = uint16(v89)
	v93 = v9 + int32(10)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v95 = int32(3)
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))))
	if base.B2i32(v94 == v95)&base.B2i32(base.Ui32(v95) < base.Ui32(v97)) != 0 {
		v106 = int32(1)
	} else {
		v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 2))))
		v106 = int32(base.Ui32(v101)>>(uint(int32(14))%32)) & int32(1)
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 150, 2))) = uint16(v106)
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))))
	if base.Ui32((v108-int32(1))&int32(255)) <= base.Ui32(int32(30)) {
		if v108 != 0 {
			v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
			base.MemoryCopy(m, v115+int32(179), l0+int32(848), v108)
		} else {
		}
		v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 880, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 178, 1))) = uint8(v121)
	} else {
	}
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4))) = v123
	v125 = F_LowResTimer(m)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4))) = v125
		v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 152, 2))) = uint16(v128)
		v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 154, 1))) = uint8(v130)
		v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 155, 1))) = uint8(v132)
		v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 912, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 211, 1))) = uint8(v134)
		v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 214, 1))))
		v138 = v136 | int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 214, 1))) = uint8(v138)
		m.G0 = v9 + int32(16)
		return
	}
}
func F_Sha256Final(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v200 int32
	_ = v200
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v242, v242__h uint64
	_, _ = v242, v242__h
	var v246, v246__h uint64
	_, _ = v246, v246__h
	var v249 int32
	_ = v249
	var v250, v250__h uint64
	_, _ = v250, v250__h
	var v253 int32
	_ = v253
	var v254, v254__h uint64
	_, _ = v254, v254__h
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628, v628__h uint64
	_, _ = v628, v628__h
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636, v636__h uint64
	_, _ = v636, v636__h
	var v639 int32
	_ = v639
	var v640, v640__h uint64
	_, _ = v640, v640__h
	var v648, v648__h uint64
	_, _ = v648, v648__h
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v688 int32
	_ = v688
	var v700 int32
	_ = v700
	var v712 int32
	_ = v712
	var v724 int32
	_ = v724
	var v736 int32
	_ = v736
	var v748 int32
	_ = v748
	var v760 int32
	_ = v760
	var v772 int32
	_ = v772
	var v784 int32
	_ = v784
	var v796 int32
	_ = v796
	var v808 int32
	_ = v808
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v846 int32
	_ = v846
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v864, v864__h uint64
	_, _ = v864, v864__h
	var v868, v868__h uint64
	_, _ = v868, v868__h
	var v871 int32
	_ = v871
	var v872, v872__h uint64
	_, _ = v872, v872__h
	var v875 int32
	_ = v875
	var v876, v876__h uint64
	_, _ = v876, v876__h
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v936 int32
	_ = v936
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v989 int32
	_ = v989
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1039 int32
	_ = v1039
	var v1041 int32
	_ = v1041
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1119 int32
	_ = v1119
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1155 int32
	_ = v1155
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1185 int32
	_ = v1185
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1246 int32
	_ = v1246
	var v1249 int32
	_ = v1249
	var v1250, v1250__h uint64
	_, _ = v1250, v1250__h
	var v1252 int32
	_ = v1252
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1258, v1258__h uint64
	_, _ = v1258, v1258__h
	var v1261 int32
	_ = v1261
	var v1262, v1262__h uint64
	_, _ = v1262, v1262__h
	var v1270, v1270__h uint64
	_, _ = v1270, v1270__h
	var v1277 int32
	_ = v1277
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if base.Ui32(v8) <= base.Ui32(int32(63)) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v8 + int32(1)
		v15 = l0 + int32(32)
		v17 = int32(128)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v8)), 0, 1))) = uint8(v17)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		if base.Ui32(int32(57)) <= base.Ui32(v19) {
			if base.Ui32(int32(63)) < base.Ui32(v19) {
			} else {
				v25 = int32(64) - v19
				if v25 == int32(0) {
				} else {
					base.MemoryFill(m, v19+v15, int32(0), v25)
				}
			}
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v33 = int32(16)
			v36 = int32(-16711936)
			v38 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v32^base.I32_rotr(v32, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v32, v38)
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v44^base.I32_rotr(v44, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v44, v38)
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v56, v38)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v68^base.I32_rotr(v68, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v68, v38)
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v80^base.I32_rotr(v80, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v80, v38)
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v92^base.I32_rotr(v92, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v92, v38)
			v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v104^base.I32_rotr(v104, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v104, v38)
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v116^base.I32_rotr(v116, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v116, v38)
			v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v128^base.I32_rotr(v128, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v128, v38)
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v140^base.I32_rotr(v140, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v140, v38)
			v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v152^base.I32_rotr(v152, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v152, v38)
			v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(base.Ui32((v164^base.I32_rotr(v164, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v164, v38)
			v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(base.Ui32((v176^base.I32_rotr(v176, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v176, v38)
			v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(base.Ui32((v188^base.I32_rotr(v188, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v188, v38)
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(base.Ui32((v200^base.I32_rotr(v200, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v200, v38)
			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(base.Ui32((v212^base.I32_rotr(v212, v33))&v36)>>(uint(v38)%32)) ^ base.I32_rotr(v212, v38)
			v224 = int32(0)
			v237 = m.G0
			v239 = v237 - int32(256)
			m.G0 = v239
			v249 = int32(32)
			v253 = int32(48)
			base.Simd_p_fx637(m, v15, v239)
			v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v276 = v224
			for {
				v280 = v276 + v239
				v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
				v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(36))), 0, 4)))
				v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(56))), 0, 4)))
				v300 = int32(4)
				v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v300)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280-int32(-64))), 0, 4))) = v283 + (v286 + (base.I32_rotl(v289, int32(15)) ^ base.I32_rotl(v289, int32(13)) ^ int32(base.Ui32(v289)>>(uint(int32(10))%32)))) + (base.I32_rotl(v302, int32(25)) ^ base.I32_rotl(v302, int32(14)) ^ int32(base.Ui32(v302)>>(uint(int32(3))%32)))
				v314 = v276 + v300
				if v314 != int32(192) {
					v276 = v314
					continue
				} else {
					break
				}
				break
			}
			v320 = v264
			v321 = v260
			v322 = v257
			v323 = v258
			v324 = v259
			v325 = v261
			v326 = v262
			v327 = v263
			v332 = int32(0)
			v333 = int32(-8)
			for {
				v334 = v239 + v332
				v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
				v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987200))), 0, 4)))
				v339 = int32(26)
				v341 = int32(21)
				v344 = int32(7)
				v353 = v335 + (v338 + (base.I32_rotl(v321, v339) ^ base.I32_rotl(v321, v341) ^ base.I32_rotl(v321, v344) + v322)) + ((v323^v324)&v321 ^ v323)
				v354 = int32(30)
				v356 = int32(19)
				v359 = int32(10)
				v367 = v353 + (base.I32_rotl(v320, v354) ^ base.I32_rotl(v320, v356) ^ base.I32_rotl(v320, v359)) + ((v320|v327)&v326 | v320&v327)
				v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(4))), 0, 4)))
				v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987204))), 0, 4)))
				v387 = v325 + v353
				v402 = v383 + (v386 + (v387&(v321^v324) ^ v324 + v323) + (base.I32_rotl(v387, v339) ^ base.I32_rotl(v387, v341) ^ base.I32_rotl(v387, v344)))
				v403 = base.I32_rotl(v367, v354) ^ base.I32_rotl(v367, v356) ^ base.I32_rotl(v367, v359) + ((v320|v367)&v327 | v320&v367) + v402
				v417 = int32(8)
				v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+v417)), 0, 4)))
				v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987208))), 0, 4)))
				v425 = v326 + v402
				v438 = v419 + (v422 + v324) + (v425&(v321^v387) ^ v321) + (base.I32_rotl(v425, v339) ^ base.I32_rotl(v425, v341) ^ base.I32_rotl(v425, v344))
				v439 = base.I32_rotl(v403, v354) ^ base.I32_rotl(v403, v356) ^ base.I32_rotl(v403, v359) + ((v367|v403)&v320 | v367&v403) + v438
				v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(12))), 0, 4)))
				v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987212))), 0, 4)))
				v461 = v327 + v438
				v474 = v455 + (v458 + v321) + (v461&(v387^v425) ^ v387) + (base.I32_rotl(v461, v339) ^ base.I32_rotl(v461, v341) ^ base.I32_rotl(v461, v344))
				v475 = base.I32_rotl(v439, v354) ^ base.I32_rotl(v439, v356) ^ base.I32_rotl(v439, v359) + ((v403|v439)&v367 | v403&v439) + v474
				v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(16))), 0, 4)))
				v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987216))), 0, 4)))
				v497 = v320 + v474
				v510 = v491 + (v494 + v387) + (v497&(v425^v461) ^ v425) + (base.I32_rotl(v497, v339) ^ base.I32_rotl(v497, v341) ^ base.I32_rotl(v497, v344))
				v511 = base.I32_rotl(v475, v354) ^ base.I32_rotl(v475, v356) ^ base.I32_rotl(v475, v359) + ((v475|v439)&v403 | v475&v439) + v510
				v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(20))), 0, 4)))
				v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987220))), 0, 4)))
				v533 = v367 + v510
				v546 = v527 + (v530 + v425) + (v533&(v497^v461) ^ v461) + (base.I32_rotl(v533, v339) ^ base.I32_rotl(v533, v341) ^ base.I32_rotl(v533, v344))
				v547 = base.I32_rotl(v511, v354) ^ base.I32_rotl(v511, v356) ^ base.I32_rotl(v511, v359) + ((v475|v511)&v439 | v475&v511) + v546
				v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(24))), 0, 4)))
				v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987224))), 0, 4)))
				v569 = v403 + v546
				v582 = v563 + (v566 + v461) + (v569&(v497^v533) ^ v497) + (base.I32_rotl(v569, v339) ^ base.I32_rotl(v569, v341) ^ base.I32_rotl(v569, v344))
				v583 = base.I32_rotl(v547, v354) ^ base.I32_rotl(v547, v356) ^ base.I32_rotl(v547, v359) + ((v511|v547)&v475 | v511&v547) + v582
				v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+int32(28))), 0, 4)))
				v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+int32(15987228))), 0, 4)))
				v605 = v439 + v582
				v618 = v599 + (v602 + v497) + (v605&(v533^v569) ^ v533) + (base.I32_rotl(v605, v339) ^ base.I32_rotl(v605, v341) ^ base.I32_rotl(v605, v344))
				v619 = base.I32_rotl(v583, v354) ^ base.I32_rotl(v583, v356) ^ base.I32_rotl(v583, v359) + ((v547|v583)&v511 | v547&v583) + v618
				v620 = v475 + v618
				v624 = v333 + v417
				if base.Ui32(v624) < base.Ui32(int32(56)) {
					v320 = v619
					v321 = v620
					v322 = v533
					v323 = v569
					v324 = v605
					v325 = v511
					v326 = v547
					v327 = v583
					v332 = v332 + int32(32)
					v333 = v624
					continue
				} else {
					break
				}
				break
			}
			v627 = int32(0)
			v630 = int32(1)
			v632 = int32(2)
			v634 = int32(3)
			v639 = int32(16)
			__sv4, __sv4__h = base.Simd_p_i32x4_splat(v619)
			__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v630, v583)
			__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v632, v547)
			__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, v634, v511)
			__sv8, __sv8__h = base.Simd_p_i32x4_splat(v620)
			__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v630, v605)
			__sv6, __sv6__h = base.Simd_p_i32x4_replace_lane(__sv7, __sv7__h, v632, v569)
			__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, v634, v533)
			base.Simd_p_fx638(m, l0, __sv1, __sv1__h, __sv5, __sv5__h)
			m.G0 = v239 + int32(256)
			v654 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v654
			v657 = v654
		} else {
			v657 = v19
		}
		v661 = int32(56) - v657
		if v661 != 0 {
			base.MemoryFill(m, v657+v15, int32(0), v661)
		} else {
		}
		v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
		v666 = int32(3)
		v667 = v665 << (uint(v666) % 32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v667
		v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
		v674 = v669<<(uint(v666)%32) | int32(base.Ui32(v665)>>(uint(int32(29))%32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v674
		v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v677 = int32(16)
		v680 = int32(-16711936)
		v682 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(base.Ui32((v676^base.I32_rotr(v676, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v676, v682)
		v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(base.Ui32((v688^base.I32_rotr(v688, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v688, v682)
		v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = int32(base.Ui32((v700^base.I32_rotr(v700, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v700, v682)
		v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(base.Ui32((v712^base.I32_rotr(v712, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v712, v682)
		v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = int32(base.Ui32((v724^base.I32_rotr(v724, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v724, v682)
		v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(base.Ui32((v736^base.I32_rotr(v736, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v736, v682)
		v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = int32(base.Ui32((v748^base.I32_rotr(v748, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v748, v682)
		v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(base.Ui32((v760^base.I32_rotr(v760, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v760, v682)
		v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = int32(base.Ui32((v772^base.I32_rotr(v772, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v772, v682)
		v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = int32(base.Ui32((v784^base.I32_rotr(v784, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v784, v682)
		v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(base.Ui32((v796^base.I32_rotr(v796, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v796, v682)
		v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(base.Ui32((v808^base.I32_rotr(v808, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v808, v682)
		v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(base.Ui32((v820^base.I32_rotr(v820, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v820, v682)
		v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = v667
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v674
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(base.Ui32((v832^base.I32_rotr(v832, v677))&v680)>>(uint(v682)%32)) ^ base.I32_rotr(v832, v682)
		v846 = int32(0)
		v859 = m.G0
		v861 = v859 - int32(256)
		m.G0 = v861
		v871 = int32(32)
		v875 = int32(48)
		base.Simd_p_fx637(m, v15, v861)
		v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v898 = v846
		for {
			v902 = v898 + v861
			v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
			v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902+int32(36))), 0, 4)))
			v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902+int32(56))), 0, 4)))
			v922 = int32(4)
			v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902+v922)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902-int32(-64))), 0, 4))) = v905 + (v908 + (base.I32_rotl(v911, int32(15)) ^ base.I32_rotl(v911, int32(13)) ^ int32(base.Ui32(v911)>>(uint(int32(10))%32)))) + (base.I32_rotl(v924, int32(25)) ^ base.I32_rotl(v924, int32(14)) ^ int32(base.Ui32(v924)>>(uint(int32(3))%32)))
			v936 = v898 + v922
			if v936 != int32(192) {
				v898 = v936
				continue
			} else {
				break
			}
			break
		}
		v942 = v886
		v943 = v882
		v944 = v879
		v945 = v880
		v946 = v881
		v947 = v883
		v948 = v884
		v949 = v885
		v954 = int32(0)
		v955 = int32(-8)
		for {
			v956 = v861 + v954
			v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 4)))
			v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987200))), 0, 4)))
			v961 = int32(26)
			v963 = int32(21)
			v966 = int32(7)
			v975 = v957 + (v960 + (base.I32_rotl(v943, v961) ^ base.I32_rotl(v943, v963) ^ base.I32_rotl(v943, v966) + v944)) + ((v945^v946)&v943 ^ v945)
			v976 = int32(30)
			v978 = int32(19)
			v981 = int32(10)
			v989 = v975 + (base.I32_rotl(v942, v976) ^ base.I32_rotl(v942, v978) ^ base.I32_rotl(v942, v981)) + ((v942|v949)&v948 | v942&v949)
			v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(4))), 0, 4)))
			v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987204))), 0, 4)))
			v1009 = v947 + v975
			v1024 = v1005 + (v1008 + (v1009&(v943^v946) ^ v946 + v945) + (base.I32_rotl(v1009, v961) ^ base.I32_rotl(v1009, v963) ^ base.I32_rotl(v1009, v966)))
			v1025 = base.I32_rotl(v989, v976) ^ base.I32_rotl(v989, v978) ^ base.I32_rotl(v989, v981) + ((v942|v989)&v949 | v942&v989) + v1024
			v1039 = int32(8)
			v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+v1039)), 0, 4)))
			v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987208))), 0, 4)))
			v1047 = v948 + v1024
			v1060 = v1041 + (v1044 + v946) + (v1047&(v943^v1009) ^ v943) + (base.I32_rotl(v1047, v961) ^ base.I32_rotl(v1047, v963) ^ base.I32_rotl(v1047, v966))
			v1061 = base.I32_rotl(v1025, v976) ^ base.I32_rotl(v1025, v978) ^ base.I32_rotl(v1025, v981) + ((v989|v1025)&v942 | v989&v1025) + v1060
			v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(12))), 0, 4)))
			v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987212))), 0, 4)))
			v1083 = v949 + v1060
			v1096 = v1077 + (v1080 + v943) + (v1083&(v1009^v1047) ^ v1009) + (base.I32_rotl(v1083, v961) ^ base.I32_rotl(v1083, v963) ^ base.I32_rotl(v1083, v966))
			v1097 = base.I32_rotl(v1061, v976) ^ base.I32_rotl(v1061, v978) ^ base.I32_rotl(v1061, v981) + ((v1025|v1061)&v989 | v1025&v1061) + v1096
			v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(16))), 0, 4)))
			v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987216))), 0, 4)))
			v1119 = v942 + v1096
			v1132 = v1113 + (v1116 + v1009) + (v1119&(v1047^v1083) ^ v1047) + (base.I32_rotl(v1119, v961) ^ base.I32_rotl(v1119, v963) ^ base.I32_rotl(v1119, v966))
			v1133 = base.I32_rotl(v1097, v976) ^ base.I32_rotl(v1097, v978) ^ base.I32_rotl(v1097, v981) + ((v1097|v1061)&v1025 | v1097&v1061) + v1132
			v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(20))), 0, 4)))
			v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987220))), 0, 4)))
			v1155 = v989 + v1132
			v1168 = v1149 + (v1152 + v1047) + (v1155&(v1119^v1083) ^ v1083) + (base.I32_rotl(v1155, v961) ^ base.I32_rotl(v1155, v963) ^ base.I32_rotl(v1155, v966))
			v1169 = base.I32_rotl(v1133, v976) ^ base.I32_rotl(v1133, v978) ^ base.I32_rotl(v1133, v981) + ((v1097|v1133)&v1061 | v1097&v1133) + v1168
			v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(24))), 0, 4)))
			v1188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987224))), 0, 4)))
			v1191 = v1025 + v1168
			v1204 = v1185 + (v1188 + v1083) + (v1191&(v1119^v1155) ^ v1119) + (base.I32_rotl(v1191, v961) ^ base.I32_rotl(v1191, v963) ^ base.I32_rotl(v1191, v966))
			v1205 = base.I32_rotl(v1169, v976) ^ base.I32_rotl(v1169, v978) ^ base.I32_rotl(v1169, v981) + ((v1133|v1169)&v1097 | v1133&v1169) + v1204
			v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956+int32(28))), 0, 4)))
			v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954+int32(15987228))), 0, 4)))
			v1227 = v1061 + v1204
			v1240 = v1221 + (v1224 + v1119) + (v1227&(v1155^v1191) ^ v1155) + (base.I32_rotl(v1227, v961) ^ base.I32_rotl(v1227, v963) ^ base.I32_rotl(v1227, v966))
			v1241 = base.I32_rotl(v1205, v976) ^ base.I32_rotl(v1205, v978) ^ base.I32_rotl(v1205, v981) + ((v1169|v1205)&v1133 | v1169&v1205) + v1240
			v1242 = v1097 + v1240
			v1246 = v955 + v1039
			if base.Ui32(v1246) < base.Ui32(int32(56)) {
				v942 = v1241
				v943 = v1242
				v944 = v1155
				v945 = v1191
				v946 = v1227
				v947 = v1133
				v948 = v1169
				v949 = v1205
				v954 = v954 + int32(32)
				v955 = v1246
				continue
			} else {
				break
			}
			break
		}
		v1249 = int32(0)
		v1252 = int32(1)
		v1254 = int32(2)
		v1256 = int32(3)
		v1261 = int32(16)
		__sv12, __sv12__h = base.Simd_p_i32x4_splat(v1241)
		__sv11, __sv11__h = base.Simd_p_i32x4_replace_lane(__sv12, __sv12__h, v1252, v1205)
		__sv10, __sv10__h = base.Simd_p_i32x4_replace_lane(__sv11, __sv11__h, v1254, v1169)
		__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v1256, v1133)
		__sv16, __sv16__h = base.Simd_p_i32x4_splat(v1242)
		__sv15, __sv15__h = base.Simd_p_i32x4_replace_lane(__sv16, __sv16__h, v1252, v1227)
		__sv14, __sv14__h = base.Simd_p_i32x4_replace_lane(__sv15, __sv15__h, v1254, v1191)
		__sv13, __sv13__h = base.Simd_p_i32x4_replace_lane(__sv14, __sv14__h, v1256, v1155)
		base.Simd_p_fx638(m, l0, __sv9, __sv9__h, __sv13, __sv13__h)
		m.G0 = v861 + int32(256)
		v1277 = int32(0)
	} else {
		v1277 = int32(-192)
	}
	return v1277
}
func F___strxfrm_l(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = F_strlen(m, l1)
	if base.Ui32(v4) < base.Ui32(l2) {
		v6 = F___stpcpy(m, l0, l1)
	} else {
	}
	return v4
}
func F_safe_hash_entry_get(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return v6
}
func F_set_page_bits(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v14 int64
	_ = v14
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v93 int32
	_ = v93
	v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))))
	v13 = base.I64_rem_u_s(l2, v12)
	v14 = l2 - v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if v15 != v14 {
		v18 = F__ma_change_bitmap_page(m, l0, l1, v14)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v18 != 0 {
				v93 = int32(1)
			} else {
				v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
				v23 = v22
				v25 = int32(0)
				v26 = int32(7)
				v31 = int32(3)
				v32 = base.I32_wrap_i64(l2+(v23^int64(-1))) * v31
				v34 = v32 & v26
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
				v41 = v38 + int32(base.Ui32(v32)>>(uint(v31)%32))
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
				v45 = (v26<<(uint(v34)%32)^int32(-1))&v42 | l3<<(uint(v34)%32)
				if v45 == v42 {
					v93 = v25
				} else {
					if base.Ui32(int32(6)) <= base.Ui32(v34) {
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v45)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
					}
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v52 = v41 - v51
					if base.Ui32(int32(3)) < base.Ui32(l3) {
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						if base.Ui32(v55) <= base.Ui32(v52) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v52
						}
					}
					if base.Ui32(int32(6)) < base.Ui32(l3) {
						if base.Ui32(int32(5)) < base.Ui32(v34) {
							v75 = int32(2)
						} else {
							v75 = int32(1)
						}
						v76 = v52 + v75
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
						if base.Ui32(v77) < base.Ui32(v76) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
						} else {
						}
						v80 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
						switch l3 - int32(4) {
						case 0, 3:
							v93 = v25
						default:
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
							if base.Ui64(v86) <= base.Ui64(v14) {
								v93 = v25
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
								v93 = v25
							}
						}
					} else {
						if int32(1)<<(uint(l3)%32)&int32(97) == int32(0) {
							if base.Ui32(int32(5)) < base.Ui32(v34) {
								v75 = int32(2)
							} else {
								v75 = int32(1)
							}
							v76 = v52 + v75
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
							if base.Ui32(v77) < base.Ui32(v76) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
							} else {
							}
							v80 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
							switch l3 - int32(4) {
							case 0, 3:
								v93 = v25
							default:
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
								if base.Ui64(v86) <= base.Ui64(v14) {
									v93 = v25
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
									v93 = v25
								}
							}
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
							if base.Ui32(v52) < base.Ui32(v66) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v52
							} else {
							}
							if l3 != 0 {
								if base.Ui32(int32(5)) < base.Ui32(v34) {
									v75 = int32(2)
								} else {
									v75 = int32(1)
								}
								v76 = v52 + v75
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
								if base.Ui32(v77) < base.Ui32(v76) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
								} else {
								}
								v80 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
								switch l3 - int32(4) {
								case 0, 3:
									v93 = v25
								default:
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
									if base.Ui64(v86) <= base.Ui64(v14) {
										v93 = v25
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
										v93 = v25
									}
								}
							} else {
								v69 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v69)
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
								if base.Ui64(v86) <= base.Ui64(v14) {
									v93 = v25
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
									v93 = v25
								}
							}
						}
					}
				}
			}
			return v93
		}
	} else {
		v23 = v14
		v25 = int32(0)
		v26 = int32(7)
		v31 = int32(3)
		v32 = base.I32_wrap_i64(l2+(v23^int64(-1))) * v31
		v34 = v32 & v26
		v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v41 = v38 + int32(base.Ui32(v32)>>(uint(v31)%32))
		v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))))
		v45 = (v26<<(uint(v34)%32)^int32(-1))&v42 | l3<<(uint(v34)%32)
		if v45 == v42 {
			v93 = v25
		} else {
			if base.Ui32(int32(6)) <= base.Ui32(v34) {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v45)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v45)
			}
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			v52 = v41 - v51
			if base.Ui32(int32(3)) < base.Ui32(l3) {
			} else {
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
				if base.Ui32(v55) <= base.Ui32(v52) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v52
				}
			}
			if base.Ui32(int32(6)) < base.Ui32(l3) {
				if base.Ui32(int32(5)) < base.Ui32(v34) {
					v75 = int32(2)
				} else {
					v75 = int32(1)
				}
				v76 = v52 + v75
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				if base.Ui32(v77) < base.Ui32(v76) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
				} else {
				}
				v80 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
				switch l3 - int32(4) {
				case 0, 3:
					v93 = v25
				default:
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
					if base.Ui64(v86) <= base.Ui64(v14) {
						v93 = v25
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
						v93 = v25
					}
				}
			} else {
				if int32(1)<<(uint(l3)%32)&int32(97) == int32(0) {
					if base.Ui32(int32(5)) < base.Ui32(v34) {
						v75 = int32(2)
					} else {
						v75 = int32(1)
					}
					v76 = v52 + v75
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
					if base.Ui32(v77) < base.Ui32(v76) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
					} else {
					}
					v80 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
					switch l3 - int32(4) {
					case 0, 3:
						v93 = v25
					default:
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
						if base.Ui64(v86) <= base.Ui64(v14) {
							v93 = v25
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
							v93 = v25
						}
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
					if base.Ui32(v52) < base.Ui32(v66) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v52
					} else {
					}
					if l3 != 0 {
						if base.Ui32(int32(5)) < base.Ui32(v34) {
							v75 = int32(2)
						} else {
							v75 = int32(1)
						}
						v76 = v52 + v75
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
						if base.Ui32(v77) < base.Ui32(v76) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76
						} else {
						}
						v80 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v80)
						switch l3 - int32(4) {
						case 0, 3:
							v93 = v25
						default:
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
							if base.Ui64(v86) <= base.Ui64(v14) {
								v93 = v25
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
								v93 = v25
							}
						}
					} else {
						v69 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v69)
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8)))
						if base.Ui64(v86) <= base.Ui64(v14) {
							v93 = v25
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 208, 8))) = v14
							v93 = v25
						}
					}
				}
			}
		}
		return v93
	}
}
func F_setval(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v66 int64
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v102 int64
	_ = v102
	var v104 int64
	_ = v104
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int64
	_ = v121
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v193 int64
	_ = v193
	var v194 int32
	_ = v194
	var v198 int64
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v210 int64
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v246 int64
	_ = v246
	var v248 int64
	_ = v248
	var v249 int32
	_ = v249
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v265 int64
	_ = v265
	var v266 int32
	_ = v266
	var v270 int64
	_ = v270
	var v271 int32
	_ = v271
	var v280 float64
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 float64
	_ = v303
	var v304 float64
	_ = v304
	var v308 int32
	_ = v308
	var v309 float64
	_ = v309
	var v310 int32
	_ = v310
	var v311 float64
	_ = v311
	var v313 int32
	_ = v313
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v436 int32
	_ = v436
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v613 int32
	_ = v613
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v642 int32
	_ = v642
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v672 int32
	_ = v672
	var v689 int32
	_ = v689
	var v711 int32
	_ = v711
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v818 int32
	_ = v818
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v900 int32
	_ = v900
	var v912 int32
	_ = v912
	var v916 int32
	_ = v916
	var v939 int32
	_ = v939
	var v954 int64
	_ = v954
	var v955 int32
	_ = v955
	var v962 int64
	_ = v962
	var v981 int64
	_ = v981
	var v996 int32
	_ = v996
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1027 int32
	_ = v1027
	var v1030 int64
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1032 int64
	_ = v1032
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1046 int64
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1060 int32
	_ = v1060
	var v1061 int32
	_ = v1061
	var v1062 int64
	_ = v1062
	var v1063 int64
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1071 int64
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1093 int32
	_ = v1093
	var v1097 int32
	_ = v1097
	var v1099 int64
	_ = v1099
	var v1100 int64
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1111 int64
	_ = v1111
	var v1116 int32
	_ = v1116
	var v1121 int32
	_ = v1121
	var v1128 int32
	_ = v1128
	var v1136 int64
	_ = v1136
	var v1137 int64
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1146 int32
	_ = v1146
	var v1151 int32
	_ = v1151
	var v1156 int32
	_ = v1156
	var v1162 int64
	_ = v1162
	var v1163 int64
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1179 int64
	_ = v1179
	var v1180 int64
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1183 int64
	_ = v1183
	var v1190 int64
	_ = v1190
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1215 int64
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int32
	_ = v1218
	var v1222 int64
	_ = v1222
	var v1224 int64
	_ = v1224
	var v1228 int64
	_ = v1228
	var v1237 int32
	_ = v1237
	var v1241 int32
	_ = v1241
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1266 int32
	_ = v1266
	var v1268 int32
	_ = v1268
	var v1282 int32
	_ = v1282
	v5 = int32(0)
	v7 = int64(0)
	v18 = m.G0
	v20 = v18 - int32(192)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = v5
	if l1 == v5 {
		v1282 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v20 + int32(192)
	return v1282
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539788, 0, 4)))
	if l3 == int32(0) {
		v47 = l1
		goto L3
	} else {
		goto L4
	}
L3:
	;
	if l2 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v30 != 0 {
		v47 = v30
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 160, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 164, 4))) = v31
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v41].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8454180), v20+int32(160))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	v1282 = int32(10)
	goto L1
L8:
	;
	v48 = l2
	goto L10
L9:
	;
	v48 = v27
	goto L10
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	switch v49&int32(63) - int32(2) {
	case 0:
		goto L26
	case 1:
		goto L25
	case 2:
		goto L24
	case 3:
		goto L23
	case 4:
		goto L22
	case 5:
		goto L21
	case 6:
		goto L20
	case 7:
		goto L18
	case 8:
		goto L17
	default:
		goto L12
	case 10:
		goto L16
	case 11:
		goto L15
	case 12:
		goto L19
	case 13:
		goto L14
	case 14:
		goto L13
	}
L11:
	;
	v1257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891756, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v1259
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v1257
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v1266].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8904515), v20)
	mBase = m.M
	v1268 = m.ExcPending
	if v1268 != 0 {
		goto L6
	} else {
		goto L292
	}
L12:
	;
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v1237 == int32(0) {
		v1282 = v5
		goto L1
	} else {
		goto L291
	}
L13:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v1212 = v1210 >> (uint(int32(31)) % 32)
	v1215 = base.I64_extend_i32_u(v1210 ^ v1212 - v1212)
	v1216 = F_get_bool_argument(m, l0, v48)
	mBase = m.M
	v1217 = m.ExcPending
	if v1217 != 0 {
		goto L6
	} else {
		goto L287
	}
L14:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1060)), 0, 4)))
	v1062 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v1063 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v1064 = F_strlen(m, v48)
	mBase = m.M
	v1066 = v20 + int32(188)
	v1069 = int32(0)
	v1071 = int64(0)
	v1075 = m.G0
	v1077 = v1075 - int32(16)
	m.G0 = v1077
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 4))) = v1069
	if v1064 != 0 {
		goto L257
	} else {
		goto L258
	}
L15:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v388 = v20 + int32(180)
	v389 = m.G0
	v391 = v389 - int32(16)
	m.G0 = v391
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	if v393 == int32(0) {
		v981 = v7
		goto L127
	} else {
		goto L128
	}
L16:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v351 = m.G0
	v352 = int32(16)
	v353 = v351 - v352
	m.G0 = v353
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 12, 4))) = v48
	v358 = F_strlen(m, v48)
	mBase = m.M
	v360 = F_find_type_eol(m, v353+int32(12), v348, int32(0), v358+v48)
	mBase = m.M
	m.G0 = v353 + v352
	goto L114
L17:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	F_my_free(m, v333)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L6
	} else {
		goto L108
	}
L18:
	;
	if v48 == v27 {
		goto L105
	} else {
		goto L106
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 184, 4))) = v48 + int32(1000)
	v280 = F_my_strtod(m, v48, v20+int32(184), v20+int32(188))
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L6
	} else {
		goto L88
	}
L20:
	;
	v270 = F_getopt_ull(m, v48, l0, v20+int32(180))
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L6
	} else {
		goto L87
	}
L21:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v202 = m.G1
	v203 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = v203
	v210 = F_strtoll(m, v48, v20+int32(188), int32(10))
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L6
	} else {
		goto L68
	}
L22:
	;
	v198 = F_getopt_ull(m, v48, l0, v20+int32(180))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L6
	} else {
		goto L67
	}
L23:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v130 = m.G1
	v131 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v131
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = v131
	v138 = F_strtoll(m, v48, v20+int32(188), int32(10))
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L6
	} else {
		goto L48
	}
L24:
	;
	v126 = F_getopt_ull(m, v48, l0, v20+int32(180))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L6
	} else {
		goto L47
	}
L25:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v58 = m.G1
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = v59
	v66 = F_strtoll(m, v48, v20+int32(188), int32(10))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L6
	} else {
		goto L28
	}
L26:
	;
	v54 = F_get_bool_argument(m, l0, v48)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v54)
	goto L12
L28:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v68 == int32(68) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v57
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v78].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8508409), v20+int32(16))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L6
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	v86 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	switch v86 & int32(255) {
	case 0:
		v102 = int64(1)
		goto L34
	default:
		goto L35
	case 69, 101:
		goto L36
	case 71, 103:
		goto L39
	case 75, 107:
		goto L41
	case 77, 109:
		goto L40
	case 80, 112:
		goto L37
	case 84, 116:
		goto L38
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(0)
	goto L12
L33:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v105 != 0 {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	v104 = v102
	goto L33
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(180))), 0, 4))) = int32(9)
	v102 = int64(0)
	goto L34
L36:
	;
	v104 = int64(1152921504606846976)
	goto L33
L37:
	;
	v104 = int64(1125899906842624)
	goto L33
L38:
	;
	v104 = int64(1099511627776)
	goto L33
L39:
	;
	v104 = int64(1073741824)
	goto L33
L40:
	;
	v104 = int64(1048576)
	goto L33
L41:
	;
	v104 = int64(1024)
	goto L33
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 32, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 40, 4))) = v48
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v114].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8784801), v20+int32(32))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L6
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v121 = F_getopt_ll_limit_value(m, v66*v104, l0, int32(0))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L6
	} else {
		goto L46
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(0)
	goto L12
L46:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = uint32(v121)
	goto L12
L47:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = uint32(v126)
	goto L12
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v140 == int32(68) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 48, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4))) = v129
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v150].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8508409), v20+int32(48))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L6
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	v158 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	switch v158 & int32(255) {
	case 0:
		v174 = int64(1)
		goto L54
	default:
		goto L55
	case 69, 101:
		goto L56
	case 71, 103:
		goto L59
	case 75, 107:
		goto L61
	case 77, 109:
		goto L60
	case 80, 112:
		goto L57
	case 84, 116:
		goto L58
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = int32(13)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(0)
	goto L12
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v177 != 0 {
		goto L62
	} else {
		goto L63
	}
L54:
	;
	v176 = v174
	goto L53
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(180))), 0, 4))) = int32(9)
	v174 = int64(0)
	goto L54
L56:
	;
	v176 = int64(1152921504606846976)
	goto L53
L57:
	;
	v176 = int64(1125899906842624)
	goto L53
L58:
	;
	v176 = int64(1099511627776)
	goto L53
L59:
	;
	v176 = int64(1073741824)
	goto L53
L60:
	;
	v176 = int64(1048576)
	goto L53
L61:
	;
	v176 = int64(1024)
	goto L53
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = v48
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v186].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8784801), v20-int32(-64))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L6
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v193 = F_getopt_ll_limit_value(m, v138*v176, l0, int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L6
	} else {
		goto L66
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(0)
	goto L12
L66:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = uint32(v193)
	goto L12
L67:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = uint32(v198)
	goto L12
L68:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	if v212 == int32(68) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v201
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v222].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8508409), v20+int32(80))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L6
	} else {
		goto L72
	}
L70:
	;
	goto L71
L71:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	switch v230 & int32(255) {
	case 0:
		v246 = int64(1)
		goto L74
	default:
		goto L75
	case 69, 101:
		goto L76
	case 71, 103:
		goto L79
	case 75, 107:
		goto L81
	case 77, 109:
		goto L80
	case 80, 112:
		goto L77
	case 84, 116:
		goto L78
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = int32(13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = int64(0)
	goto L12
L73:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v249 != 0 {
		goto L82
	} else {
		goto L83
	}
L74:
	;
	v248 = v246
	goto L73
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(180))), 0, 4))) = int32(9)
	v246 = int64(0)
	goto L74
L76:
	;
	v248 = int64(1152921504606846976)
	goto L73
L77:
	;
	v248 = int64(1125899906842624)
	goto L73
L78:
	;
	v248 = int64(1099511627776)
	goto L73
L79:
	;
	v248 = int64(1073741824)
	goto L73
L80:
	;
	v248 = int64(1048576)
	goto L73
L81:
	;
	v248 = int64(1024)
	goto L73
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 4))) = v48
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v258].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8784801), v20+int32(96))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L6
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v265 = F_getopt_ll_limit_value(m, v210*v248, l0, int32(0))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L6
	} else {
		goto L86
	}
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = int64(0)
	goto L12
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v265
	goto L12
L87:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v270
	goto L12
L88:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 184, 4)))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	if v283 == int32(0) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v303 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v304 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v308 = base.F64_ne(v304, float64(0)) & base.F64_lt(v304, v280)
	if v308 != 0 {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	if v286 == int32(0) {
		goto L89
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v289
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v296].(func(*base.Module, int32, int32, int32))(m, int32(0), int32(8950105), v20+int32(112))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L6
	} else {
		goto L94
	}
L93:
	;
	goto L92
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4))) = int32(13)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = float64(0)
	goto L12
L95:
	;
	v309 = v304
	goto L97
L96:
	;
	v309 = v280
	goto L97
L97:
	;
	v310 = base.F64_lt(v309, v303)
	if v310 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v311 = v303
	goto L100
L99:
	;
	v311 = v309
	goto L100
L100:
	;
	if v308|v310 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(144))), 0, 8))) = v311
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = v313
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 136, 8))) = v280
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
	m.T0[v324].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8608918), v20+int32(128))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L6
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v311
	goto L12
L104:
	;
	goto L103
L105:
	;
	v331 = int32(8951523)
	goto L107
L106:
	;
	v331 = v48
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v331
	goto L12
L108:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893408, 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539788, 0, 4)))
	if v48 == v340 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v342 = int32(8951523)
	goto L111
L110:
	;
	v342 = v48
	goto L111
L111:
	;
	v344 = F_my_strdup(m, v342, int32(16))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L6
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v344
	if v344 != 0 {
		goto L12
	} else {
		goto L113
	}
L113:
	;
	v1241 = int32(8)
	goto L11
L114:
	;
	if v360 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v369 = F_strtoul(m, v48, v20+int32(188), int32(10))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L6
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	if v360 < int32(0) {
		goto L124
	} else {
		goto L125
	}
L118:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 1))))
	if v372 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v369
	goto L12
L120:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	if base.Ui32(v369) < base.Ui32(v376) {
		goto L119
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v1241 = int32(13)
	goto L11
L123:
	;
	goto L122
L124:
	;
	v1241 = int32(3)
	goto L11
L125:
	;
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v360 - int32(1)
	goto L12
L127:
	;
	m.G0 = v391 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v981
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v996 == int32(0) {
		v1282 = v5
		goto L1
	} else {
		goto L240
	}
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = int32(0)
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	if v398 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v402 = v48
	v404 = v48
	v405 = v7
	v414 = v5
	goto L132
L130:
	;
	v962 = v7
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = int32(0)
	v981 = v962
	goto L127
L132:
	;
	v417 = v414 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v417
	v422 = v402
	goto L135
L133:
	;
	v962 = v954
	goto L131
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 12, 4))) = v404
	v451 = v391 + int32(12)
	v453 = F_strlen(m, v404)
	mBase = m.M
	v454 = v453 + v404
	v455 = int32(0)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	if v469 == v455 {
		v939 = v455
		goto L145
	} else {
		goto L146
	}
L135:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
	if v436 == int32(0) {
		v447 = v422
		goto L134
	} else {
		goto L137
	}
L136:
	;
	v444 = v422 + int32(1)
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	if v445 != 0 {
		goto L141
	} else {
		goto L142
	}
L137:
	;
	if v436 != int32(44) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v422 = v422 + int32(1)
	goto L135
L139:
	;
	goto L140
L140:
	;
	goto L136
L141:
	;
	v446 = v444
	goto L143
L142:
	;
	v446 = v422
	goto L143
L143:
	;
	v447 = v446
	goto L134
L144:
	;
	if v939 <= int32(0) {
		goto L236
	} else {
		goto L237
	}
L145:
	;
	goto L144
L146:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 4)))
	if v473 == int32(0) {
		v939 = v455
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	if base.Ui32(v480) < base.Ui32(v454) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4))) = v916
	v939 = v912 + int32(1)
	goto L145
L149:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	if v900 == v454 {
		v939 = v455
		goto L145
	} else {
		goto L233
	}
L151:
	;
	if v840 != 0 {
		goto L149
	} else {
		goto L226
	}
L152:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519884, 0, 4)))
	v489 = v473
	v490 = v455
	v491 = v455
	v494 = v455
	v498 = v455
	goto L155
L153:
	;
	goto L154
L154:
	;
	goto L200
L155:
	;
	goto L160
L156:
	;
	v839 = v719
	v840 = v720
	v843 = v723
	goto L151
L157:
	;
	if v613 != 0 {
		goto L175
	} else {
		goto L176
	}
L158:
	;
	v602 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 1))))
	v604 = v585
	v613 = v602
	goto L157
L159:
	;
	v585 = v454
	v588 = v489 + (v454 - v480)
	goto L158
L160:
	;
	v505 = v480
	v508 = v489
	goto L163
L163:
	;
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))))
	switch v522 - int32(44) {
	case 0, 17:
		v585 = v505
		v588 = v508
		goto L158
	default:
		goto L165
	}
L165:
	;
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v522)), 0, 1))))
	v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 1))))
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v527)), 0, 1))))
	if v526 != v529 {
		v604 = v505
		v613 = v527
		goto L157
	} else {
		goto L166
	}
L166:
	;
	v531 = int32(1)
	v534 = v505 + v531
	if v534 != v454 {
		v505 = v534
		v508 = v508 + v531
		goto L163
	} else {
		goto L167
	}
L167:
	;
	goto L159
L172:
	;
	v733 = v498 + int32(1)
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v733<<(uint(int32(2))%32))), 0, 4)))
	if v737 != 0 {
		v489 = v737
		v490 = v719
		v491 = v720
		v494 = v723
		v498 = v733
		goto L155
	} else {
		goto L198
	}
L173:
	;
	if v613 != 0 {
		goto L194
	} else {
		goto L195
	}
L174:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
	switch v689 - int32(44) {
	case 0, 17:
		v719 = v490
		v720 = v491
		v723 = v494
		goto L172
	default:
		goto L173
	}
L175:
	;
	if base.Ui32(v604) < base.Ui32(v454) {
		v719 = v490
		v720 = v491
		v723 = v494
		goto L172
	} else {
		goto L178
	}
L176:
	;
	goto L177
L177:
	;
	if base.Ui32(v454) <= base.Ui32(v604) {
		v654 = v604
		goto L180
	} else {
		goto L181
	}
L178:
	;
	v672 = v604
	goto L174
L180:
	;
	v912 = v498
	v916 = v654
	goto L148
L181:
	;
	v625 = v604
	v628 = v454 - v604
	goto L182
L182:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 1))))
	if v642 != int32(32) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	v912 = v498
	v916 = v454
	goto L148
L184:
	;
	goto L188
L185:
	;
	goto L186
L186:
	;
	v649 = int32(1)
	v652 = v628 - v649
	if v652 != 0 {
		v625 = v625 + v649
		v628 = v652
		goto L182
	} else {
		goto L193
	}
L187:
	;
	if base.Ui32(v625) < base.Ui32(v454) {
		v719 = v490
		v720 = v491
		v723 = v494
		goto L172
	} else {
		goto L192
	}
L188:
	;
	switch v642 - int32(44) {
	case 0, 17:
		v654 = v625
		goto L180
	default:
		goto L187
	}
L192:
	;
	v672 = v625
	goto L174
L193:
	;
	goto L183
L194:
	;
	v711 = int32(0)
	goto L196
L195:
	;
	v711 = int32(0)
	goto L196
L196:
	;
	if v711 != 0 {
		v719 = v490
		v720 = v491
		v723 = v494
		goto L172
	} else {
		goto L197
	}
L197:
	;
	v719 = v498
	v720 = v491 + int32(1)
	v723 = v672
	goto L172
L198:
	;
	goto L156
L200:
	;
	goto L201
L201:
	;
	goto L210
L210:
	;
	goto L211
L211:
	;
	v801 = v472 + int32(4)
	v804 = v473
	v805 = v455
	v806 = v455
	v808 = v455
	v809 = v455
	goto L218
L218:
	;
	v818 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v804)), 0, 1))))
	if v818 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	v839 = v826
	v840 = v827
	v843 = v828
	goto L151
L220:
	;
	v912 = v808
	v916 = v480
	goto L148
L221:
	;
	goto L222
L222:
	;
	v821 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 1))))
	switch v821 - int32(44) {
	case 0, 17:
		v826 = v805
		v827 = v806
		v828 = v809
		goto L223
	default:
		goto L224
	}
L223:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4)))
	if v831 != 0 {
		v801 = v801 + int32(4)
		v804 = v831
		v805 = v826
		v806 = v827
		v808 = v808 + int32(1)
		v809 = v828
		goto L218
	} else {
		goto L225
	}
L224:
	;
	v826 = v808
	v827 = v806 + int32(1)
	v828 = v480
	goto L223
L225:
	;
	goto L219
L226:
	;
	v939 = v455
	goto L145
L233:
	;
	goto L234
L234:
	;
	if v840 != int32(1) {
		v939 = int32(-1)
		goto L145
	} else {
		goto L235
	}
L235:
	;
	v912 = v839
	v916 = v843
	goto L148
L236:
	;
	v981 = int64(0)
	goto L127
L237:
	;
	goto L238
L238:
	;
	v954 = int64(1)<<(uint(base.I64_extend_i32_u(v939-int32(1)))%64) | v405
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 0, 1))))
	if v955 != 0 {
		v402 = v447
		v404 = v447
		v405 = v954
		v414 = v417
		goto L132
	} else {
		goto L239
	}
L239:
	;
	goto L133
L240:
	;
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519884, 0, 4)))
	v1006 = v48
	v1007 = int32(8576305)
	goto L243
L241:
	;
	if v1027 == int32(0) {
		goto L247
	} else {
		goto L248
	}
L242:
	;
	v1027 = v1014 - v1017
	goto L241
L243:
	;
	v1012 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006)), 0, 1))))
	v1014 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005+v1012)), 0, 1))))
	v1015 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 0, 1))))
	v1017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005+v1015)), 0, 1))))
	if v1014 != v1017 {
		goto L242
	} else {
		goto L245
	}
L244:
	;
	v1027 = int32(0)
	goto L241
L245:
	;
	v1019 = int32(1)
	if v1012 != 0 {
		v1006 = v1006 + v1019
		v1007 = v1007 + v1019
		goto L243
	} else {
		goto L246
	}
L246:
	;
	goto L244
L247:
	;
	v1030 = int64(-1)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1032 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v1030<<(uint(v1032)%64) ^ v1030
	v1282 = v5
	goto L1
L248:
	;
	goto L249
L249:
	;
	v1040 = F_strtol(m, v48, v20+int32(188), int32(10))
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L6
	} else {
		goto L250
	}
L250:
	;
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	v1043 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1042)), 0, 1))))
	if v1043 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v1046
	v1282 = v5
	goto L1
L252:
	;
	v1046 = base.I64_extend_i32_s(v1040)
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4)))
	if int64(base.Ui64(int64(base.Ui64(v1046)>>(uint(int64(1))%64)))>>(uint(base.I64_extend_i32_u(v1050-int32(1)))%64)) == int64(0) {
		goto L251
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v1241 = int32(13)
	goto L11
L255:
	;
	goto L254
L256:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v1190
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 188, 4)))
	if v1206 == int32(0) {
		goto L12
	} else {
		goto L285
	}
L257:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4))) = v48
	v1085 = v48 + v1064
	v1086 = F_find_type_eol(m, v1077+int32(12), v1060, int32(9), v1085)
	mBase = m.M
	if v1086 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L258:
	;
	v1190 = v1062
	goto L259
L259:
	;
	m.G0 = v1077 + int32(16)
	goto L256
L260:
	;
	if v1181 != 0 {
		goto L282
	} else {
		goto L283
	}
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 4))) = v1156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(184))), 0, 4))) = v1085 - v1156
	v1179 = v1162
	v1180 = v1163
	v1181 = v1164
	goto L260
L262:
	;
	v1156 = v48
	v1162 = v1071
	v1163 = v1071
	v1164 = v1069
	goto L261
L263:
	;
	goto L264
L264:
	;
	v1093 = v48
	v1097 = v1086
	v1099 = v1071
	v1100 = v1071
	v1101 = v1069
	goto L265
L265:
	;
	if v1061 == v1097 {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	v1156 = v1146
	v1162 = v1136
	v1163 = v1137
	v1164 = v1138
	goto L261
L267:
	;
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4)))
	if base.Ui32(v1085) <= base.Ui32(v1140) {
		v1179 = v1136
		v1180 = v1137
		v1181 = v1138
		goto L260
	} else {
		goto L279
	}
L268:
	;
	v1104 = int32(1)
	if v1101 == int32(0) {
		v1136 = v1099
		v1137 = v1100
		v1138 = v1104
		goto L267
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	v1111 = int64(1) << (uint(base.I64_extend_i32_u(v1097-int32(1))) % 64)
	if v1111&(v1099|v1100) != int64(0) {
		v1156 = v1093
		v1162 = v1099
		v1163 = v1100
		v1164 = v1101
		goto L261
	} else {
		goto L272
	}
L271:
	;
	v1156 = v1093
	v1162 = v1099
	v1163 = v1100
	v1164 = v1104
	goto L261
L272:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4)))
	if base.Ui32(v1085) <= base.Ui32(v1116) {
		v1156 = v1093
		v1162 = v1099
		v1163 = v1100
		v1164 = v1101
		goto L261
	} else {
		goto L273
	}
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4))) = v1116 + int32(1)
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 1))))
	if v1121 != int32(61) {
		v1156 = v1093
		v1162 = v1099
		v1163 = v1100
		v1164 = v1101
		goto L261
	} else {
		goto L274
	}
L274:
	;
	v1128 = F_find_type_eol(m, v1077+int32(12), int32(18539732), int32(9), v1085)
	mBase = m.M
	switch v1128 {
	case 0:
		v1156 = v1093
		v1162 = v1099
		v1163 = v1100
		v1164 = v1101
		goto L261
	case 1:
		goto L275
	case 2:
		goto L277
	default:
		goto L276
	}
L275:
	;
	v1136 = v1099
	v1137 = v1100 | v1111
	v1138 = v1101
	goto L267
L276:
	;
	if v1063&v1111 == int64(0) {
		goto L275
	} else {
		goto L278
	}
L277:
	;
	v1136 = v1099 | v1111
	v1137 = v1100
	v1138 = v1101
	goto L267
L278:
	;
	v1136 = v1099 | v1111
	v1137 = v1100
	v1138 = v1101
	goto L267
L279:
	;
	v1142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 0, 1))))
	if v1142 != int32(44) {
		v1156 = v1093
		v1162 = v1136
		v1163 = v1137
		v1164 = v1138
		goto L261
	} else {
		goto L280
	}
L280:
	;
	v1146 = v1140 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1077)), 12, 4))) = v1146
	v1151 = F_find_type_eol(m, v1077+int32(12), v1060, int32(9), v1085)
	mBase = m.M
	if v1151 != 0 {
		v1093 = v1146
		v1097 = v1151
		v1099 = v1136
		v1100 = v1137
		v1101 = v1138
		goto L265
	} else {
		goto L281
	}
L281:
	;
	goto L266
L282:
	;
	v1183 = v1063
	goto L284
L283:
	;
	v1183 = v1062
	goto L284
L284:
	;
	v1190 = (v1183 | v1179) & (v1180 ^ int64(-1))
	goto L259
L285:
	;
	v1241 = int32(13)
	goto L11
L286:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = v1228
	goto L12
L287:
	;
	v1218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v1216 != int32(base.Ui32(v1218)>>(uint(int32(31))%32)) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v1228 = v1222 | v1215
	goto L286
L289:
	;
	goto L290
L290:
	;
	v1224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v1228 = v1224 & (v1215 ^ int64(-1))
	goto L286
L291:
	;
	v1241 = v1237
	goto L11
L292:
	;
	v1282 = v1241
	goto L1
}
func F_sha256_crypt_r(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v41 int32
	_ = v41
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v227 int32
	_ = v227
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v282, v282__h uint64
	_, _ = v282, v282__h
	var v286, v286__h uint64
	_, _ = v286, v286__h
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v331 int32
	_ = v331
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v516 int32
	_ = v516
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v541 int32
	_ = v541
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v652 int32
	_ = v652
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v671 int32
	_ = v671
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v690 int32
	_ = v690
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v756 int32
	_ = v756
	var v765 int32
	_ = v765
	var v774 int32
	_ = v774
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v788 int64
	_ = v788
	v15 = m.G0
	v17 = v15 - int32(96)
	m.G0 = v17
	v20 = v17 - int32(112)
	m.G0 = v20
	if base.Ui32(int32(4097)) <= base.Ui32(l1) {
		v24 = F___wrap_malloc(m, l1)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v32 = v20
			v33 = v24
			v34 = int32(32)
			v35 = v32 - v34
			m.G0 = v35
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(24))), 0, 4))) = int32(0)
			v41 = int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v41)), 0, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 4))) = l0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = l1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = l0
			v56 = m.G0
			v58 = v56 - int32(128)
			m.G0 = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v17
			v63 = F_wc_InitSha256(m, v58+int32(12))
			mBase = m.M
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v64 + int32(4)
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
			if v68 != 0 {
				v70 = v64
				v72 = v68
				for {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v70 + int32(8)
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
					v79 = F_wc_Sha256Update(m, v58+int32(12), v72, v78)
					mBase = m.M
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v80 + int32(4)
					v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
					if v84 != 0 {
						v70 = v80
						v72 = v84
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v91 = F_wc_Sha256Final(m, v58+int32(12), v17+v34)
			mBase = m.M
			m.G0 = v58 + int32(128)
			v95 = F_wc_InitSha256(m, v20)
			mBase = m.M
			v96 = F_wc_Sha256Update(m, v20, l0, l1)
			mBase = m.M
			v98 = F_wc_Sha256Update(m, v20, l2, int32(20))
			mBase = m.M
			if base.Ui32(int32(33)) <= base.Ui32(l1) {
				v108 = l1
				for {
					v115 = int32(32)
					v118 = F_wc_Sha256Update(m, v20, v17+v115, v115)
					mBase = m.M
					v119 = int32(32)
					v120 = v108 - v119
					if base.Ui32(v119) < base.Ui32(v120) {
						v108 = v120
						continue
					} else {
						break
					}
					break
				}
				v125 = F_wc_Sha256Update(m, v20, v17+int32(32), v120)
				mBase = m.M
				v151 = l1
				for {
					if v151&int32(1) != 0 {
						v160 = int32(32)
						v163 = F_wc_Sha256Update(m, v20, v17+v160, v160)
						mBase = m.M
					} else {
						v164 = F_wc_Sha256Update(m, v20, l0, l1)
						mBase = m.M
					}
					v166 = int32(base.Ui32(v151) >> (uint(int32(1)) % 32))
					if v166 != 0 {
						v151 = v166
						continue
					} else {
						break
					}
					break
				}
				v182 = int32(0)
			} else {
				v128 = F_wc_Sha256Update(m, v20, v17+int32(32), l1)
				mBase = m.M
				if l1 != 0 {
					v151 = l1
					for {
						if v151&int32(1) != 0 {
							v160 = int32(32)
							v163 = F_wc_Sha256Update(m, v20, v17+v160, v160)
							mBase = m.M
						} else {
							v164 = F_wc_Sha256Update(m, v20, l0, l1)
							mBase = m.M
						}
						v166 = int32(base.Ui32(v151) >> (uint(int32(1)) % 32))
						if v166 != 0 {
							v151 = v166
							continue
						} else {
							break
						}
						break
					}
					v182 = int32(0)
				} else {
					v182 = int32(1)
				}
			}
			v185 = F_wc_Sha256Final(m, v20, v17+int32(32))
			mBase = m.M
			v186 = F_wc_InitSha256(m, v20)
			mBase = m.M
			v195 = int32(0)
			for {
				v203 = F_wc_Sha256Update(m, v20, l2, int32(20))
				mBase = m.M
				v205 = v195 + int32(1)
				v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
				if base.Ui32(v205) < base.Ui32(v206+int32(16)) {
					v195 = v205
					continue
				} else {
					break
				}
				break
			}
			v212 = F_wc_Sha256Final(m, v20, v17-int32(-64))
			mBase = m.M
			base.MemoryCopy(m, v35, v17-int32(-64), int32(20))
			v217 = F_wc_InitSha256(m, v20)
			mBase = m.M
			if v182 == int32(0) {
				v227 = l1
				for {
					v234 = F_wc_Sha256Update(m, v20, l0, l1)
					mBase = m.M
					v236 = v227 - int32(1)
					if v236 != 0 {
						v227 = v236
						continue
					} else {
						break
					}
					break
				}
			} else {
			}
			v253 = F_wc_Sha256Final(m, v20, v17-int32(-64))
			mBase = m.M
			if base.Ui32(l1) < base.Ui32(int32(32)) {
				v363 = l1
			} else {
				v257 = l1 - int32(32)
				v263 = (int32(base.Ui32(v257)>>(uint(int32(5))%32)) + int32(1)) & int32(3)
				if v263 != 0 {
					v269 = v263
					v274 = v33
					for {
						v282, v282__h, v286, v286__h = base.Simd_p_fx991(m, v17, v274)
						v292 = v269 - int32(1)
						if v292 != 0 {
							v269 = v292
							v274 = v274 + int32(32)
							continue
						} else {
							break
						}
						break
					}
					v293 = l1 - v263<<(uint(int32(5))%32)
				} else {
					v293 = l1
				}
				if base.Ui32(v257) < base.Ui32(int32(96)) {
					v363 = v293
				} else {
					v311 = v293
					v318 = v33 + (l1 - v293)
					for {
						v325 = int32(80)
						v331 = int32(0)
						v326, v326__h, v330, v330__h = base.Simd_p_fx992(m, v17, v325, v318, v331, v318-int32(-64))
						v357 = int32(128)
						v360 = v311 - v357
						if base.Ui32(int32(31)) < base.Ui32(v360) {
							v311 = v360
							v318 = v318 + v357
							continue
						} else {
							break
						}
						break
					}
					v363 = v360
				}
			}
			if v363 != 0 {
				base.MemoryCopy(m, l1+v33-v363, v17-int32(-64), v363)
			} else {
			}
			if l4 == int32(0) {
			} else {
				v384 = F_wc_InitSha256(m, v20)
				mBase = m.M
				v385 = int32(32)
				v388 = F_wc_Sha256Update(m, v20, v17+v385, v385)
				mBase = m.M
				v389 = F_wc_Sha256Update(m, v20, v33, l1)
				mBase = m.M
				v392 = F_wc_Sha256Final(m, v20, v17-int32(-64))
				mBase = m.M
				if l4 == int32(1) {
				} else {
					v395 = int32(1)
					v401 = v395
					v406 = int32(0)
					for {
						v413 = F_wc_InitSha256(m, v20)
						mBase = m.M
						v414 = int32(3)
						v415 = base.I32_div_u_s(v401, v414)
						v418 = int32(1)
						v420 = int32(7)
						v421 = base.I32_div_u_s(v401, v420)
						v427 = (v406 ^ int32(-1)) & v418
						if v427 != 0 {
							v428 = F_wc_Sha256Update(m, v20, v33, l1)
							mBase = m.M
						} else {
							v432 = F_wc_Sha256Update(m, v20, v17-int32(-64), int32(32))
							mBase = m.M
						}
						if v415*v414-v418 != v406 {
							v437 = F_wc_Sha256Update(m, v20, v35, int32(20))
							mBase = m.M
						} else {
						}
						if v406 != v421*v420-int32(1) {
							v439 = F_wc_Sha256Update(m, v20, v33, l1)
							mBase = m.M
						} else {
						}
						if v427 != 0 {
							v443 = F_wc_Sha256Update(m, v20, v17-int32(-64), int32(32))
							mBase = m.M
						} else {
							v444 = F_wc_Sha256Update(m, v20, v33, l1)
							mBase = m.M
						}
						v447 = F_wc_Sha256Final(m, v20, v17-int32(-64))
						mBase = m.M
						v448 = int32(1)
						v451 = v406 + v448
						if l4-v395 != v451 {
							v401 = v401 + v448
							v406 = v451
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 1))))
			v468 = int32(2)
			v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v467)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))) = uint8(v470)
			v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 1))))
			v473 = int32(63)
			v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v475)
			v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 85, 1))))
			v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v477)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 1))) = uint8(v480)
			v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 75, 1))))
			v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v485)
			v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))))
			v488 = int32(8)
			v489 = v487 << (uint(v488) % 32)
			v490 = int32(16)
			v493 = int32(12)
			v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v489|v467<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))) = uint8(v497)
			v500 = int32(6)
			v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v489|v472)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v504)
			v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 65, 1))))
			v508 = v506 << (uint(v488) % 32)
			v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v508|v477<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v516)
			v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v482|v508)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))) = uint8(v523)
			v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 66, 1))))
			v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 86, 1))))
			v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))))
			v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v527)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 11, 1))) = uint8(v530)
			v533 = v526 << (uint(v488) % 32)
			v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v533|v527<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))) = uint8(v541)
			v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v525|v533)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))) = uint8(v548)
			v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))) = uint8(v552)
			v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 67, 1))))
			v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v554)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 15, 1))) = uint8(v557)
			v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 87, 1))))
			v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v562)
			v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 1))))
			v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 19, 1))) = uint8(v567)
			v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 78, 1))))
			v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v572)
			v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 77, 1))))
			v576 = v574 << (uint(v488) % 32)
			v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v576|v554<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v584)
			v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v576|v559)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))) = uint8(v591)
			v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 1))))
			v595 = v593 << (uint(v488) % 32)
			v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v595|v564<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 18, 1))) = uint8(v603)
			v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v569|v595)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 17, 1))) = uint8(v610)
			v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 79, 1))))
			v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v612)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 23, 1))) = uint8(v615)
			v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 69, 1))))
			v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 1))) = uint8(v620)
			v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 1))))
			v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 27, 1))) = uint8(v625)
			v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 90, 1))))
			v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))) = uint8(v630)
			v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 91, 1))))
			v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v632)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 31, 1))) = uint8(v635)
			v637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 81, 1))))
			v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v640)
			v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 89, 1))))
			v644 = v642 << (uint(v488) % 32)
			v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v644|v612<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 22, 1))) = uint8(v652)
			v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v644|v617)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 21, 1))) = uint8(v659)
			v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 1))))
			v663 = v661 << (uint(v488) % 32)
			v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v663|v622<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 26, 1))) = uint8(v671)
			v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v627|v663)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 25, 1))) = uint8(v678)
			v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 71, 1))))
			v682 = v680 << (uint(v488) % 32)
			v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v682|v632<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 30, 1))) = uint8(v690)
			v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v682|v637)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 29, 1))) = uint8(v697)
			v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 82, 1))))
			v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v699)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 35, 1))) = uint8(v702)
			v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
			v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 1))) = uint8(v707)
			v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 93, 1))))
			v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 1))) = uint8(v712)
			v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 73, 1))))
			v717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v714)>>(uint(v468)%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 39, 1))) = uint8(v717)
			v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 94, 1))))
			v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))) = uint8(v722)
			v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 95, 1))))
			v727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v724)>>(uint(int32(4))%32)))), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))) = uint8(v727)
			v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))))
			v731 = v729 << (uint(v488) % 32)
			v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v704|v731)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 33, 1))) = uint8(v737)
			v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v731|v699<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 34, 1))) = uint8(v746)
			v748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 83, 1))))
			v750 = v748 << (uint(v488) % 32)
			v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v709|v750)>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 37, 1))) = uint8(v756)
			v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v750|v714<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 38, 1))) = uint8(v765)
			v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v719|v724<<(uint(v488)%32))>>(uint(v500)%32))&v473)), 15918464, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 41, 1))) = uint8(v774)
			if base.Ui32(int32(4097)) <= base.Ui32(l1) {
				if v33 == int32(0) {
				} else {
					v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v781 == int32(0) {
					} else {
						v785 = F_malloc_usable_size(m, v33)
						mBase = m.M
						v788 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v785))
					}
				}
				F_dlfree(m, v33)
				mBase = m.M
			} else {
			}
			m.G0 = v17 + int32(96)
			return
		}
	} else {
		v30 = v20 - (l1+int32(15))&int32(-16)
		m.G0 = v30
		v32 = v30
		v33 = v30
		v34 = int32(32)
		v35 = v32 - v34
		m.G0 = v35
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(24))), 0, 4))) = int32(0)
		v41 = int32(20)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v41)), 0, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(16))), 0, 4))) = l0
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v41
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = l0
		v56 = m.G0
		v58 = v56 - int32(128)
		m.G0 = v58
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v17
		v63 = F_wc_InitSha256(m, v58+int32(12))
		mBase = m.M
		v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v64 + int32(4)
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
		if v68 != 0 {
			v70 = v64
			v72 = v68
			for {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v70 + int32(8)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
				v79 = F_wc_Sha256Update(m, v58+int32(12), v72, v78)
				mBase = m.M
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 124, 4))) = v80 + int32(4)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
				if v84 != 0 {
					v70 = v80
					v72 = v84
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v91 = F_wc_Sha256Final(m, v58+int32(12), v17+v34)
		mBase = m.M
		m.G0 = v58 + int32(128)
		v95 = F_wc_InitSha256(m, v20)
		mBase = m.M
		v96 = F_wc_Sha256Update(m, v20, l0, l1)
		mBase = m.M
		v98 = F_wc_Sha256Update(m, v20, l2, int32(20))
		mBase = m.M
		if base.Ui32(int32(33)) <= base.Ui32(l1) {
			v108 = l1
			for {
				v115 = int32(32)
				v118 = F_wc_Sha256Update(m, v20, v17+v115, v115)
				mBase = m.M
				v119 = int32(32)
				v120 = v108 - v119
				if base.Ui32(v119) < base.Ui32(v120) {
					v108 = v120
					continue
				} else {
					break
				}
				break
			}
			v125 = F_wc_Sha256Update(m, v20, v17+int32(32), v120)
			mBase = m.M
			v151 = l1
			for {
				if v151&int32(1) != 0 {
					v160 = int32(32)
					v163 = F_wc_Sha256Update(m, v20, v17+v160, v160)
					mBase = m.M
				} else {
					v164 = F_wc_Sha256Update(m, v20, l0, l1)
					mBase = m.M
				}
				v166 = int32(base.Ui32(v151) >> (uint(int32(1)) % 32))
				if v166 != 0 {
					v151 = v166
					continue
				} else {
					break
				}
				break
			}
			v182 = int32(0)
		} else {
			v128 = F_wc_Sha256Update(m, v20, v17+int32(32), l1)
			mBase = m.M
			if l1 != 0 {
				v151 = l1
				for {
					if v151&int32(1) != 0 {
						v160 = int32(32)
						v163 = F_wc_Sha256Update(m, v20, v17+v160, v160)
						mBase = m.M
					} else {
						v164 = F_wc_Sha256Update(m, v20, l0, l1)
						mBase = m.M
					}
					v166 = int32(base.Ui32(v151) >> (uint(int32(1)) % 32))
					if v166 != 0 {
						v151 = v166
						continue
					} else {
						break
					}
					break
				}
				v182 = int32(0)
			} else {
				v182 = int32(1)
			}
		}
		v185 = F_wc_Sha256Final(m, v20, v17+int32(32))
		mBase = m.M
		v186 = F_wc_InitSha256(m, v20)
		mBase = m.M
		v195 = int32(0)
		for {
			v203 = F_wc_Sha256Update(m, v20, l2, int32(20))
			mBase = m.M
			v205 = v195 + int32(1)
			v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
			if base.Ui32(v205) < base.Ui32(v206+int32(16)) {
				v195 = v205
				continue
			} else {
				break
			}
			break
		}
		v212 = F_wc_Sha256Final(m, v20, v17-int32(-64))
		mBase = m.M
		base.MemoryCopy(m, v35, v17-int32(-64), int32(20))
		v217 = F_wc_InitSha256(m, v20)
		mBase = m.M
		if v182 == int32(0) {
			v227 = l1
			for {
				v234 = F_wc_Sha256Update(m, v20, l0, l1)
				mBase = m.M
				v236 = v227 - int32(1)
				if v236 != 0 {
					v227 = v236
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v253 = F_wc_Sha256Final(m, v20, v17-int32(-64))
		mBase = m.M
		if base.Ui32(l1) < base.Ui32(int32(32)) {
			v363 = l1
		} else {
			v257 = l1 - int32(32)
			v263 = (int32(base.Ui32(v257)>>(uint(int32(5))%32)) + int32(1)) & int32(3)
			if v263 != 0 {
				v269 = v263
				v274 = v33
				for {
					v282, v282__h, v286, v286__h = base.Simd_p_fx991(m, v17, v274)
					v292 = v269 - int32(1)
					if v292 != 0 {
						v269 = v292
						v274 = v274 + int32(32)
						continue
					} else {
						break
					}
					break
				}
				v293 = l1 - v263<<(uint(int32(5))%32)
			} else {
				v293 = l1
			}
			if base.Ui32(v257) < base.Ui32(int32(96)) {
				v363 = v293
			} else {
				v311 = v293
				v318 = v33 + (l1 - v293)
				for {
					v325 = int32(80)
					v331 = int32(0)
					v326, v326__h, v330, v330__h = base.Simd_p_fx992(m, v17, v325, v318, v331, v318-int32(-64))
					v357 = int32(128)
					v360 = v311 - v357
					if base.Ui32(int32(31)) < base.Ui32(v360) {
						v311 = v360
						v318 = v318 + v357
						continue
					} else {
						break
					}
					break
				}
				v363 = v360
			}
		}
		if v363 != 0 {
			base.MemoryCopy(m, l1+v33-v363, v17-int32(-64), v363)
		} else {
		}
		if l4 == int32(0) {
		} else {
			v384 = F_wc_InitSha256(m, v20)
			mBase = m.M
			v385 = int32(32)
			v388 = F_wc_Sha256Update(m, v20, v17+v385, v385)
			mBase = m.M
			v389 = F_wc_Sha256Update(m, v20, v33, l1)
			mBase = m.M
			v392 = F_wc_Sha256Final(m, v20, v17-int32(-64))
			mBase = m.M
			if l4 == int32(1) {
			} else {
				v395 = int32(1)
				v401 = v395
				v406 = int32(0)
				for {
					v413 = F_wc_InitSha256(m, v20)
					mBase = m.M
					v414 = int32(3)
					v415 = base.I32_div_u_s(v401, v414)
					v418 = int32(1)
					v420 = int32(7)
					v421 = base.I32_div_u_s(v401, v420)
					v427 = (v406 ^ int32(-1)) & v418
					if v427 != 0 {
						v428 = F_wc_Sha256Update(m, v20, v33, l1)
						mBase = m.M
					} else {
						v432 = F_wc_Sha256Update(m, v20, v17-int32(-64), int32(32))
						mBase = m.M
					}
					if v415*v414-v418 != v406 {
						v437 = F_wc_Sha256Update(m, v20, v35, int32(20))
						mBase = m.M
					} else {
					}
					if v406 != v421*v420-int32(1) {
						v439 = F_wc_Sha256Update(m, v20, v33, l1)
						mBase = m.M
					} else {
					}
					if v427 != 0 {
						v443 = F_wc_Sha256Update(m, v20, v17-int32(-64), int32(32))
						mBase = m.M
					} else {
						v444 = F_wc_Sha256Update(m, v20, v33, l1)
						mBase = m.M
					}
					v447 = F_wc_Sha256Final(m, v20, v17-int32(-64))
					mBase = m.M
					v448 = int32(1)
					v451 = v406 + v448
					if l4-v395 != v451 {
						v401 = v401 + v448
						v406 = v451
						continue
					} else {
						break
					}
					break
				}
			}
		}
		v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 1))))
		v468 = int32(2)
		v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v467)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 3, 1))) = uint8(v470)
		v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 84, 1))))
		v473 = int32(63)
		v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v475)
		v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 85, 1))))
		v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v477)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 1))) = uint8(v480)
		v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 75, 1))))
		v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v485)
		v487 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 74, 1))))
		v488 = int32(8)
		v489 = v487 << (uint(v488) % 32)
		v490 = int32(16)
		v493 = int32(12)
		v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v489|v467<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))) = uint8(v497)
		v500 = int32(6)
		v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v489|v472)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v504)
		v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 65, 1))))
		v508 = v506 << (uint(v488) % 32)
		v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v508|v477<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v516)
		v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v482|v508)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 5, 1))) = uint8(v523)
		v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 66, 1))))
		v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 86, 1))))
		v527 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 76, 1))))
		v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v527)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 11, 1))) = uint8(v530)
		v533 = v526 << (uint(v488) % 32)
		v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v533|v527<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))) = uint8(v541)
		v548 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v525|v533)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 9, 1))) = uint8(v548)
		v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))) = uint8(v552)
		v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 67, 1))))
		v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v554)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 15, 1))) = uint8(v557)
		v559 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 87, 1))))
		v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))) = uint8(v562)
		v564 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 1))))
		v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v564)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 19, 1))) = uint8(v567)
		v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 78, 1))))
		v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 1))) = uint8(v572)
		v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 77, 1))))
		v576 = v574 << (uint(v488) % 32)
		v584 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v576|v554<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v584)
		v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v576|v559)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 13, 1))) = uint8(v591)
		v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 1))))
		v595 = v593 << (uint(v488) % 32)
		v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v595|v564<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 18, 1))) = uint8(v603)
		v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v569|v595)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 17, 1))) = uint8(v610)
		v612 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 79, 1))))
		v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v612)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 23, 1))) = uint8(v615)
		v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 69, 1))))
		v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 1))) = uint8(v620)
		v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 70, 1))))
		v625 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 27, 1))) = uint8(v625)
		v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 90, 1))))
		v630 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 1))) = uint8(v630)
		v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 91, 1))))
		v635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v632)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 31, 1))) = uint8(v635)
		v637 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 81, 1))))
		v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v640)
		v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 89, 1))))
		v644 = v642 << (uint(v488) % 32)
		v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v644|v612<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 22, 1))) = uint8(v652)
		v659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v644|v617)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 21, 1))) = uint8(v659)
		v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 1))))
		v663 = v661 << (uint(v488) % 32)
		v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v663|v622<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 26, 1))) = uint8(v671)
		v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v627|v663)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 25, 1))) = uint8(v678)
		v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 71, 1))))
		v682 = v680 << (uint(v488) % 32)
		v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v682|v632<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 30, 1))) = uint8(v690)
		v697 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v682|v637)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 29, 1))) = uint8(v697)
		v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 82, 1))))
		v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v699)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 35, 1))) = uint8(v702)
		v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 72, 1))))
		v707 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 1))) = uint8(v707)
		v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 93, 1))))
		v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 1))) = uint8(v712)
		v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 73, 1))))
		v717 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v714)>>(uint(v468)%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 39, 1))) = uint8(v717)
		v719 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 94, 1))))
		v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 1))) = uint8(v722)
		v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 95, 1))))
		v727 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v724)>>(uint(int32(4))%32)))), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 42, 1))) = uint8(v727)
		v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))))
		v731 = v729 << (uint(v488) % 32)
		v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v704|v731)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 33, 1))) = uint8(v737)
		v746 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v731|v699<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 34, 1))) = uint8(v746)
		v748 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 83, 1))))
		v750 = v748 << (uint(v488) % 32)
		v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v709|v750)>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 37, 1))) = uint8(v756)
		v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v750|v714<<(uint(v490)%32))>>(uint(v493)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 38, 1))) = uint8(v765)
		v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v719|v724<<(uint(v488)%32))>>(uint(v500)%32))&v473)), 15918464, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 41, 1))) = uint8(v774)
		if base.Ui32(int32(4097)) <= base.Ui32(l1) {
			if v33 == int32(0) {
			} else {
				v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v781 == int32(0) {
				} else {
					v785 = F_malloc_usable_size(m, v33)
					mBase = m.M
					v788 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v785))
				}
			}
			F_dlfree(m, v33)
			mBase = m.M
		} else {
		}
		m.G0 = v17 + int32(96)
		return
	}
}
func F_skip_str_constant(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v7 = l0 + int32(8)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int32, int32) int32)(m, v5, v7, v8, v9)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v11
	if int32(0) < v11 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	return v82
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v78)), 0, 4))) = v77
	v82 = v76
	goto L3
L5:
	;
	v19 = v11
	goto L8
L6:
	;
	goto L7
L7:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v71) < base.Ui32(v72) {
		goto L24
	} else {
		goto L25
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = v22 + v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(int32(127)) < base.Ui32(v25) {
		v55 = v23
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32, int32, int32, int32) int32)(m, v56, v7, v55, v57)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L22
	}
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32))), 15988992, 4)))
	if v30 <= int32(36) {
		v55 = v23
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v25 != int32(92) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v52 = int32(-2)
	v76 = v52
	v77 = v52
	v78 = int32(16)
	goto L4
L14:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v47<<(uint(int32(2))%32))), 0, 4)))
	v76 = v37
	v77 = v51
	v78 = v38
	goto L4
L15:
	;
	if v25 != int32(34) {
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v41 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v41
	v44 = F_json_handle_esc(m, l0)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L1
	} else {
		goto L20
	}
L18:
	;
	v37 = int32(0)
	v38 = int32(32)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v39 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	v76 = v37
	v77 = int32(0)
	v78 = v38
	goto L4
L20:
	;
	if v44 != 0 {
		v82 = v41
		goto L3
	} else {
		goto L21
	}
L21:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v55 = v46
	goto L10
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v59
	if int32(0) < v59 {
		v19 = v59
		goto L8
	} else {
		goto L23
	}
L23:
	;
	goto L9
L24:
	;
	v74 = int32(-1)
	goto L26
L25:
	;
	v74 = int32(-3)
	goto L26
L26:
	;
	v76 = v74
	v77 = v74
	v78 = int32(16)
	goto L4
}
func F_sn_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v14 = v12 - v13
	if base.Ui32(v11) < base.Ui32(v14) {
		v16 = v11
	} else {
		v16 = v14
	}
	if v16 != 0 {
		if v16 != 0 {
			base.MemoryCopy(m, v10, v13, v16)
		} else {
		}
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v19 = v18 + v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v19
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		v22 = v21 - v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
		v24 = v22
		v25 = v19
	} else {
		v24 = v11
		v25 = v10
	}
	if base.Ui32(v24) < base.Ui32(l2) {
		v27 = v24
	} else {
		v27 = l2
	}
	if v27 != 0 {
		if v27 != 0 {
			base.MemoryCopy(m, v25, l1, v27)
		} else {
		}
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v30 = v29 + v27
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v30
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v32 - v27
		v35 = v30
	} else {
		v35 = v25
	}
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))) = uint8(v36)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v38
	return l2
}
func F_sort_one_index_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v94 int64
	_ = v94
	var v101 int64
	_ = v101
	var v109 int64
	_ = v109
	var v115 int64
	_ = v115
	var v123 int64
	_ = v123
	var v133 int64
	_ = v133
	var v144 int64
	_ = v144
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v174 int64
	_ = v174
	var v178 int64
	_ = v178
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v196 int64
	_ = v196
	var v200 int64
	_ = v200
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v211 int64
	_ = v211
	var v214 int64
	_ = v214
	var v217 int64
	_ = v217
	var v218 int32
	_ = v218
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int64
	_ = v272
	var v273 int64
	_ = v273
	var v275 int64
	_ = v275
	var v277 int64
	_ = v277
	var v280 int64
	_ = v280
	var v282 int64
	_ = v282
	var v284 int64
	_ = v284
	var v286 int64
	_ = v286
	var v308 int64
	_ = v308
	var v317 int64
	_ = v317
	var v325 int64
	_ = v325
	var v331 int64
	_ = v331
	var v337 int64
	_ = v337
	var v347 int64
	_ = v347
	var v358 int64
	_ = v358
	var v370 int64
	_ = v370
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v388 int64
	_ = v388
	var v389 int64
	_ = v389
	var v393 int64
	_ = v393
	var v397 int64
	_ = v397
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v406 int64
	_ = v406
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v416 int64
	_ = v416
	var v417 int32
	_ = v417
	var v420 int64
	_ = v420
	var v422 int64
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int64
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v482 int32
	_ = v482
	var v504 int32
	_ = v504
	v15 = m.G0
	v17 = v15 - int32(1072)
	m.G0 = v17
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	v20 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8))) = v19 + v20
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	v28 = v17 - (v23+int32(15))&int32(131056)
	m.G0 = v28
	v31 = F__mi_fetch_keypage(m, l1, l2, l3, v28, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(1072)
	return v504
L2:
	;
	v504 = int32(1)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v31 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v38 = v17 + int32(32)
	v40 = F_longlong10_to_str(m, l3, v38, int32(-10))
	mBase = m.M
	goto L8
L6:
	;
	goto L7
L7:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v46 = base.I32_extend8_s(v45)
	if int32(0) <= v46 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v38
	F_mi_check_print_error(m, l0, int32(8513193), v17)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	goto L2
L10:
	;
	v456 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 2))))
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))))
	v462 = v457 | v450<<(uint(int32(8))%32)&int32(32512)
	v463 = v456 - v462
	if v463 != 0 {
		goto L59
	} else {
		goto L60
	}
L11:
	;
	v64 = v28 + v60 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4))) = v64
	v67 = int32(0) - v60
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 1, 1))))
	v81 = v64
	goto L16
L12:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if v55 != int32(4) {
		v450 = v46
		goto L10
	} else {
		goto L15
	}
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 300, 4)))
	if v50 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v60 = v50
	v61 = int32(0)
	goto L11
L15:
	;
	v60 = int32(0)
	v61 = int32(1)
	goto L11
L16:
	;
	if v61 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	v450 = v440
	goto L10
L18:
	;
	goto L17
L19:
	;
	v227 = v81
	goto L21
L20:
	;
	v90 = v81 - v60
	switch v60 - int32(1) {
	case 0:
		goto L24
	case 1:
		goto L25
	case 2:
		goto L26
	case 3:
		goto L27
	case 4:
		goto L28
	case 5:
		goto L29
	case 6:
		goto L30
	default:
		v214 = int64(-1)
		goto L23
	}
L21:
	;
	if base.Ui32(v68+(v28+v45<<(uint(int32(8))%32)&int32(32512))) <= base.Ui32(v227) {
		goto L18
	} else {
		goto L34
	}
L22:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	F__mi_kpointer(m, l1, v218+v67, v220)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L3
	} else {
		goto L31
	}
L23:
	;
	v217 = v214
	goto L22
L24:
	;
	v211 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v214 = v211 << (uint(int64(10)) % 64)
	goto L23
L25:
	;
	v204 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v207 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))))
	v217 = v204<<(uint(int64(18))%64) | v207<<(uint(int64(10))%64)
	goto L22
L26:
	;
	v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))))
	v196 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2, 1))))
	v200 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v217 = v193<<(uint(int64(18))%64) | v196<<(uint(int64(10))%64) | v200<<(uint(int64(26))%64)
	goto L22
L27:
	;
	v178 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2, 1))))
	v181 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 3, 1))))
	v185 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 1, 1))))
	v189 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v217 = v178<<(uint(int64(18))%64) | v181<<(uint(int64(10))%64) | v185<<(uint(int64(26))%64) | v189<<(uint(int64(34))%64)
	goto L22
L28:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(1))), 0, 4)))
	v166 = int32(8)
	v174 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	v217 = base.I64_extend_i32_u(int32(base.Ui32((v160^base.I32_rotr(v160, int32(16)))&int32(-16711936))>>(uint(v166)%32))^base.I32_rotr(v160, v166))<<(uint(int64(10))%64) | v174<<(uint(int64(42))%64)
	goto L22
L29:
	;
	v123 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))))
	v133 = int64(8)
	v144 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(4))), 0, 2))))
	v217 = (v123<<(uint(int64(40))%64)&int64(280375465082880) | v123<<(uint(int64(24))%64)&int64(1095216660480) | (v123<<(uint(v133)%64)&int64(4278190080) | int64(base.Ui64(v123)>>(uint(v133)%64))&int64(16711680) | (v144<<(uint(v133)%64)&int64(65280) | int64(base.Ui64(v144<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L22
L30:
	;
	v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))))
	v101 = int64(16)
	v109 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 2))))
	v115 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 6, 1))))
	v217 = (v94<<(uint(int64(48))%64) | (v94<<(uint(int64(32))%64)&int64(280375465082880) | v94<<(uint(v101)%64)&int64(1095216660480)) | (v94&int64(4278190080) | v109<<(uint(v101)%64)&int64(16711680) | (v115 | v109&int64(65280)))) << (uint(int64(10)) % 64)
	goto L22
L31:
	;
	v223 = F_sort_one_index_1(m, l0, l1, l2, v217, l4)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L3
	} else {
		goto L32
	}
L32:
	;
	if v223 != 0 {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4)))
	v227 = v225
	goto L21
L34:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4)))
	v234 = m.T0[v233].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, v60, v17+int32(1068), v17+int32(32))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	if v234 == int32(0) {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if v238 != int32(4) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4)))
	v81 = v438
	goto L16
L38:
	;
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 1))))
	if v241 != int32(255) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v257 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+(v17+int32(32)))), 0, 1))))
	if int32(0) <= v257 {
		goto L37
	} else {
		goto L43
	}
L40:
	;
	v253 = v241 + int32(1)
	goto L39
L41:
	;
	goto L42
L42:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 34, 1))))
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 33, 1))))
	v253 = v246 | v247<<(uint(int32(8))%32) + int32(3)
	goto L39
L43:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 576, 4)))
	v269 = v17 + int32(32) + v234 - (int32(0) + v267)
	switch v267 - int32(2) {
	case 0:
		goto L46
	case 1:
		goto L47
	case 2:
		goto L48
	case 3:
		goto L49
	case 4:
		goto L50
	case 5:
		goto L51
	case 6:
		goto L52
	default:
		v416 = int64(0)
		goto L45
	}
L44:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1068, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 576, 4)))
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 8)))
	F__mi_dpointer(m, l1, v423+v67-v426, v428)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L3
	} else {
		goto L56
	}
L45:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 560, 1))))
	if v417&int32(5) != 0 {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v410 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1, 1))))
	v411 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v416 = v410 | v411<<(uint(int64(8))%64)
	goto L45
L47:
	;
	v401 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 2, 1))))
	v402 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1, 1))))
	v406 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v416 = v401 | v402<<(uint(int64(8))%64) | v406<<(uint(int64(16))%64)
	goto L45
L48:
	;
	v388 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 3, 1))))
	v389 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 2, 1))))
	v393 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 1, 1))))
	v397 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v416 = v388 | v389<<(uint(int64(8))%64) | v393<<(uint(int64(16))%64) | v397<<(uint(int64(24))%64)
	goto L45
L49:
	;
	v370 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(1))), 0, 4)))
	v381 = int32(8)
	v416 = v370<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v375^base.I32_rotr(v375, int32(16)))&int32(-16711936))>>(uint(v381)%32))^base.I32_rotr(v375, v381))
	goto L45
L50:
	;
	v337 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))))
	v347 = int64(8)
	v358 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269+int32(4))), 0, 2))))
	v416 = v337<<(uint(int64(40))%64)&int64(280375465082880) | v337<<(uint(int64(24))%64)&int64(1095216660480) | (v337<<(uint(v347)%64)&int64(4278190080) | int64(base.Ui64(v337)>>(uint(v347)%64))&int64(16711680) | (v358<<(uint(v347)%64)&int64(65280) | int64(base.Ui64(v358<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L45
L51:
	;
	v308 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))))
	v317 = int64(16)
	v325 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 4, 2))))
	v331 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 6, 1))))
	v416 = v308<<(uint(int64(48))%64)&int64(71776119061217280) | (v308<<(uint(int64(32))%64)&int64(280375465082880) | v308<<(uint(v317)%64)&int64(1095216660480)) | (v308&int64(4278190080) | v325<<(uint(v317)%64)&int64(16711680) | (v331 | v325&int64(65280)))
	goto L45
L52:
	;
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8)))
	v273 = int64(56)
	v275 = int64(65280)
	v277 = int64(40)
	v280 = int64(16711680)
	v282 = int64(24)
	v284 = int64(4278190080)
	v286 = int64(8)
	v416 = v272<<(uint(v273)%64) | v272&v275<<(uint(v277)%64) | (v272&v280<<(uint(v282)%64) | v272&v284<<(uint(v286)%64)) | (int64(base.Ui64(v272)>>(uint(v286)%64))&v284 | int64(base.Ui64(v272)>>(uint(v282)%64))&v280 | (int64(base.Ui64(v272)>>(uint(v277)%64))&v275 | int64(base.Ui64(v272)>>(uint(v273)%64))))
	goto L45
L53:
	;
	v422 = v416
	goto L55
L54:
	;
	v420 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 272, 4))))
	v422 = v416 * v420
	goto L55
L55:
	;
	goto L44
L56:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v434 = F_sort_one_index_1(m, l0, l1, v431+int32(352), v422, l4)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L3
	} else {
		goto L57
	}
L57:
	;
	if v434 != 0 {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	goto L37
L59:
	;
	base.MemoryFill(m, v462+v28, int32(0), v463)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v468 = F_my_pwrite(m, l4, v28, v456, v19, int32(36))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L3
	} else {
		goto L62
	}
L62:
	;
	if v468 == int32(0) {
		v504 = int32(0)
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v472 = m.G1
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+int32(368))), 0, 4)))
	goto L64
L64:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v476
	F_mi_check_print_error(m, l0, int32(8697308), v17+int32(16))
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L3
	} else {
		goto L65
	}
L65:
	;
	goto L2
}
func F_str_to_DDhhmmssff_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v14 int64
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v77 int64
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v384 int32
	_ = v384
	var v391 int64
	_ = v391
	var v393 int64
	_ = v393
	var v394 int64
	_ = v394
	var v396 int64
	_ = v396
	var v400 int64
	_ = v400
	var v402 int32
	_ = v402
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v430 int32
	_ = v430
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v539 int32
	_ = v539
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v683 int32
	_ = v683
	var v687 int64
	_ = v687
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v728 int32
	_ = v728
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v739 int32
	_ = v739
	var v755 int32
	_ = v755
	var v764 int32
	_ = v764
	var v770 int32
	_ = v770
	var v784 int32
	_ = v784
	v1 = l0
	v14 = int64(0)
	v16 = m.G0
	v18 = v16 - int32(48)
	m.G0 = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = l1
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 1))) = uint8(v1)
	v22 = l1 + l2
	if l2 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v18 + int32(48)
	return v784
L2:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v770 | v764
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v755
	v784 = int32(1)
	goto L1
L3:
	;
	v755 = v739
	v764 = int32(2)
	goto L2
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v79
	if v79 == v22 {
		v114 = v22
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v77 = v14
	v79 = l1
	goto L4
L6:
	;
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v29 = l1
	v39 = l2
	v42 = v14
	goto L8
L8:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(1)+v44)), 0, 1))))
	if v46&int32(4) == int32(0) {
		v77 = v42
		v79 = v29
		goto L4
	} else {
		goto L10
	}
L9:
	;
	v77 = v57
	v79 = v22
	goto L4
L10:
	;
	v57 = base.I64_extend8_s(base.I64_extend_i32_u(v44)) + v42*int64(10) - int64(48)
	if base.Ui64(int64(42949672955958)) < base.Ui64(v57) {
		v739 = v29
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v60 = int32(1)
	v63 = v39 - v60
	if v63 != 0 {
		v29 = v29 + v60
		v39 = v63
		v42 = v57
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v114
	v130 = v22 - v114
	if v114 == v79 {
		goto L25
	} else {
		goto L26
	}
L14:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v89 = v79
	goto L15
L15:
	;
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(1)+v104)), 0, 1))))
	if v106&int32(8) == int32(0) {
		v114 = v89
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v114 = v79 + (l1 + l2 - v79)
	goto L13
L17:
	;
	v112 = v89 + int32(1)
	if v112 != v22 {
		v89 = v112
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	if base.Ui32(v22) <= base.Ui32(v430) {
		goto L62
	} else {
		goto L63
	}
L20:
	;
	v420 = int32(12) - v412<<(uint(int32(2))%32)
	if v420 == int32(0) {
		v430 = v402
		goto L19
	} else {
		goto L60
	}
L21:
	;
	v402 = v216
	v412 = v180
	v414 = v234
	goto L20
L22:
	;
	v402 = v286
	v412 = v234
	v414 = v309
	goto L20
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(0)
	v391 = base.I64_div_u_s(v77, int64(10000))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = uint32(v391)
	v393 = int64(100)
	v394 = base.I64_div_u_s(v77, v393)
	v396 = base.I64_rem_u_s(v394, v393)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = uint32(v396)
	v400 = v77 - v394*v393
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4))) = uint32(v400)
	v430 = v114
	goto L19
L24:
	;
	v182 = v179 + int32(1)
	v183 = int32(0)
	if v177 == v22 {
		v216 = v177
		v225 = v183
		goto L33
	} else {
		goto L34
	}
L25:
	;
	if v130 < int32(2) {
		goto L23
	} else {
		goto L29
	}
L26:
	;
	if base.Ui32(v130) < base.Ui32(int32(2)) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+v136)), 1, 1))))
	if v138&int32(4) == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = uint32(v77)
	v177 = v114
	v178 = v18 + int32(16) | int32(4)
	v179 = v135
	v180 = int32(1)
	goto L24
L29:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
	if v152 != int32(58) {
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 1, 1))))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156+v157)), 1, 1))))
	if v159&int32(4) == int32(0) {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = int32(0)
	if base.Ui64(int64(4294967294)) < base.Ui64(v77) {
		v739 = v114
		goto L3
	} else {
		goto L32
	}
L32:
	;
	v173 = v114 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v173
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = uint32(v77)
	v177 = v173
	v178 = v18 + int32(16) | int32(8)
	v179 = v156
	v180 = int32(2)
	goto L24
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v216
	v234 = v180 + int32(1)
	if v234 == int32(4) {
		v430 = v216
		goto L19
	} else {
		goto L39
	}
L34:
	;
	v185 = v177
	v194 = v183
	goto L35
L35:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v200)), 0, 1))))
	if v202&int32(4) == int32(0) {
		v216 = v185
		v225 = v194
		goto L33
	} else {
		goto L37
	}
L36:
	;
	v216 = v22
	v225 = v212
	goto L33
L37:
	;
	v212 = base.I32_extend8_s(v200) + v194*int32(10) - int32(48)
	v214 = v185 + int32(1)
	if v214 != v22 {
		v185 = v214
		v194 = v212
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v22-v216 < int32(2) {
		goto L21
	} else {
		goto L40
	}
L40:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 1))))
	if v240 != int32(58) {
		goto L21
	} else {
		goto L41
	}
L41:
	;
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 1, 1))))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v243)), 0, 1))))
	if v245&int32(4) == int32(0) {
		goto L21
	} else {
		goto L42
	}
L42:
	;
	v251 = v216 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v251
	v253 = int32(0)
	if v251 == v22 {
		v286 = v251
		v296 = v253
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v303 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16)+v234<<(uint(v303)%32))), 0, 4))) = v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v286
	v309 = v180 + v303
	if v309 == int32(4) {
		v430 = v286
		goto L19
	} else {
		goto L49
	}
L44:
	;
	v255 = v251
	v265 = v253
	goto L45
L45:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v270)), 0, 1))))
	if v272&int32(4) == int32(0) {
		v286 = v255
		v296 = v265
		goto L43
	} else {
		goto L47
	}
L46:
	;
	v286 = v22
	v296 = v282
	goto L43
L47:
	;
	v282 = base.I32_extend8_s(v270) + v265*int32(10) - int32(48)
	v284 = v255 + int32(1)
	if v284 != v22 {
		v255 = v284
		v265 = v282
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	if v22-v286 < int32(2) {
		goto L22
	} else {
		goto L50
	}
L50:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 1))))
	if v315 != int32(58) {
		goto L22
	} else {
		goto L51
	}
L51:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 1, 1))))
	v320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v318)), 0, 1))))
	if v320&int32(4) == int32(0) {
		goto L22
	} else {
		goto L52
	}
L52:
	;
	v326 = v286 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v326
	v328 = int32(0)
	if v326 == v22 {
		v361 = v326
		v370 = v328
		goto L53
	} else {
		goto L54
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(16)+v309<<(uint(int32(2))%32))), 0, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v361
	v384 = v180 + int32(3)
	if v384 == int32(4) {
		v430 = v361
		goto L19
	} else {
		goto L59
	}
L54:
	;
	v330 = v326
	v339 = v328
	goto L55
L55:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v345)), 0, 1))))
	if v347&int32(4) == int32(0) {
		v361 = v330
		v370 = v339
		goto L53
	} else {
		goto L57
	}
L56:
	;
	v361 = v22
	v370 = v357
	goto L53
L57:
	;
	v357 = base.I32_extend8_s(v345) + v339*int32(10) - int32(48)
	v359 = v330 + int32(1)
	if v359 != v22 {
		v330 = v359
		v339 = v357
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
L59:
	;
	v402 = v361
	v412 = v309
	v414 = v384
	goto L20
L60:
	;
	base.MemoryFill(m, v18+int32(16)+v414<<(uint(int32(2))%32), int32(0), v420)
	v430 = v402
	goto L19
L61:
	;
	v640 = v22 - v639
	if v640 < int32(2) {
		goto L96
	} else {
		goto L97
	}
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(0)
	v639 = v430
	goto L61
L63:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))))
	if v446 != int32(46) {
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v449 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = v430 + int32(1)
	v457 = v18 + int32(12)
	v459 = v18 + int32(44)
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v468 = v466 + int32(6)
	if base.Ui32(v22) < base.Ui32(v468) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
	v639 = v636
	goto L61
L66:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v546 = v545 - v466
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v546
	if base.Ui32(v546) <= base.Ui32(int32(5)) {
		goto L80
	} else {
		goto L81
	}
L67:
	;
	v470 = v22
	goto L69
L68:
	;
	v470 = v468
	goto L69
L69:
	;
	if base.Ui32(v470) <= base.Ui32(v466) {
		v539 = v449
		goto L66
	} else {
		goto L70
	}
L70:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v475 = v473 + int32(1)
	v476 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+v476)), 0, 1))))
	if v478&int32(4) != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v483 = base.I32_extend8_s(v476) - int32(48)
	v485 = v466 + int32(1)
	if base.Ui32(v470) <= base.Ui32(v485) {
		v519 = v483
		v520 = v485
		goto L74
	} else {
		goto L75
	}
L72:
	;
	goto L73
L73:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v530 | int32(1)
	v539 = v449
	goto L66
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4))) = v520
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4))) = v526 + int32(1)
	v539 = v519
	goto L66
L75:
	;
	v492 = v483
	v493 = v485
	goto L76
L76:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 1))))
	v500 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+v498)), 0, 1))))
	if v500&int32(4) == int32(0) {
		v519 = v492
		v520 = v493
		goto L74
	} else {
		goto L78
	}
L77:
	;
	v519 = v510
	v520 = v470
	goto L74
L78:
	;
	v510 = base.I32_extend8_s(v498) + v492*int32(10) - int32(48)
	v512 = v493 + int32(1)
	if v512 != v470 {
		v492 = v510
		v493 = v512
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L77
L80:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v466-v550)<<(uint(int32(3))%32)+int32(18548240))), 0, 4)))
	v558 = v539 * v556
	goto L82
L81:
	;
	v558 = v539
	goto L82
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(32))), 0, 4))) = v558
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	if base.Ui32(v22) <= base.Ui32(v560) {
		v579 = v560
		goto L83
	} else {
		goto L84
	}
L83:
	;
	if base.Ui32(v579) < base.Ui32(v22) {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 1))))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v566 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562+v564)), 1, 1))))
	if v566&int32(4) == int32(0) {
		v579 = v560
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = base.I32_extend8_s(v562)*int32(100) - int32(4800)
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v579 = v577
	goto L83
L86:
	;
	goto L65
L87:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v590 = v579
	goto L91
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4))) = v579
	goto L86
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4))) = v606
	if v606 == v579 {
		goto L86
	} else {
		goto L95
	}
L91:
	;
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 1))))
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582+int32(1)+v596)), 0, 1))))
	if v598&int32(4) == int32(0) {
		v606 = v590
		goto L90
	} else {
		goto L93
	}
L92:
	;
	v606 = v22
	goto L90
L93:
	;
	v604 = v590 + int32(1)
	if v604 != v22 {
		v590 = v604
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v609 | int32(16)
	goto L65
L96:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
	if base.Ui64(int64(4294967295)) < base.Ui64(base.I64_extend_i32_u(v670)+base.I64_extend_i32_u(v672)*int64(24)) {
		v739 = v639
		goto L3
	} else {
		goto L103
	}
L97:
	;
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 0, 1))))
	if v643|int32(32) != int32(101) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v648 = int32(1)
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v652 = v650 + v648
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 1, 1))))
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+v653)), 0, 1))))
	if v655&int32(4) != 0 {
		v755 = v639
		v764 = v648
		goto L2
	} else {
		goto L99
	}
L99:
	;
	switch v653 - int32(43) {
	case 0, 2:
		goto L100
	default:
		goto L96
	}
L100:
	;
	if v640 == int32(2) {
		goto L96
	} else {
		goto L101
	}
L101:
	;
	v662 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 2, 1))))
	v664 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652+v662)), 0, 1))))
	if v664&int32(4) != 0 {
		v755 = v639
		v764 = v648
		goto L2
	} else {
		goto L102
	}
L102:
	;
	goto L96
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(0)
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4))) = v683
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4))) = int32(2)
	v687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 8))) = v687
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = v672*int32(24) + v670
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v639
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	if base.Ui32(int32(59)) < base.Ui32(v694) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v734 = int32(1)
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v735 | v734
	v784 = v734
	goto L1
L105:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	if base.Ui32(int32(59)) < base.Ui32(v697) {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if base.Ui32(l5) < base.Ui32(v700) {
		goto L104
	} else {
		goto L107
	}
L107:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v705 = v702*int32(24) + v700
	if base.Ui32(v705) <= base.Ui32(l4) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v726 = int32(0)
	if v639 == v22 {
		v784 = v726
		goto L1
	} else {
		goto L116
	}
L109:
	;
	if v697 != int32(59) {
		goto L108
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = int32(999999)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = int64(253403070523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v722 | int32(2)
	goto L108
L112:
	;
	if v694 != int32(59) {
		goto L108
	} else {
		goto L113
	}
L113:
	;
	if l4 != v705 {
		goto L108
	} else {
		goto L114
	}
L114:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if base.Ui32(v712) <= base.Ui32(int32(999999)) {
		goto L108
	} else {
		goto L115
	}
L115:
	;
	goto L111
L116:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v728 | int32(1)
	v784 = v726
	goto L1
}
func F_str_to_datetime_or_date(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v37 int32
	_ = v37
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v227 int32
	_ = v227
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = int64(0)
	v18 = int32(1)
	v20 = v10 + int32(23)
	v22 = v10 + int32(28)
	v24 = v10 + int32(24)
	v30, v30__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v6
	if l1 == v6 {
		v70 = l0
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v10 + int32(32)
	return v275
L2:
	;
	if v252 != 0 {
		v275 = v18
		goto L1
	} else {
		goto L49
	}
L3:
	;
	v77 = l0 - v70 + l1
	if v77 != 0 {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v47 = l0
	goto L5
L5:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(1)+v53)), 0, 1))))
	if v55&int32(8) == int32(0) {
		v70 = v47
		goto L3
	} else {
		goto L7
	}
L6:
	;
	v70 = v61
	goto L3
L7:
	;
	v61 = v47 + int32(1)
	if base.Ui32(v61) < base.Ui32(l1+l0) {
		v47 = v61
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v94 = v70 - v92 + v77
	if v94 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L10:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	v80 = base.B2i32(v78 == int32(45))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v80)
	if v80 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v89)
	v92 = v70
	goto L9
L13:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v84 != int32(43) {
		v92 = v70
		goto L9
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v92 = v70 + int32(1)
	goto L9
L16:
	;
	goto L15
L17:
	;
	v139 = v92 - v132 + v94
	if v139 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L18:
	;
	v132 = v92
	goto L17
L19:
	;
	goto L20
L20:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v109 = v92
	goto L21
L21:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(1)+v115)), 0, 1))))
	if v117&int32(8) == int32(0) {
		v132 = v109
		goto L17
	} else {
		goto L23
	}
L22:
	;
	v132 = v123
	goto L17
L23:
	;
	v123 = v109 + int32(1)
	if base.Ui32(v123) < base.Ui32(v92+v94) {
		v109 = v123
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	goto L2
L26:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v227 | int32(4)
	v231, v231__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l2, int32(16), v231, v231__h)
	base.Simd_p_v128_store(m, l2, int32(0), v30, v30__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-1)
	v252 = int32(1)
	goto L25
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v150 = v148 + int32(1)
	v160 = int32(0)
	v161 = v139
	goto L31
L30:
	;
	if v194&int32(255) != 0 {
		goto L44
	} else {
		goto L45
	}
L31:
	;
	v165 = v161 + (v132 - int32(2))
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(1))), 0, 1))))
	v170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v168)), 0, 1))))
	if v170&int32(20) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v194 = v190
	v195 = int32(0)
	goto L30
L33:
	;
	v192 = v161 - int32(1)
	if v192 != 0 {
		v160 = v190
		v161 = v192
		goto L31
	} else {
		goto L43
	}
L34:
	;
	if v170&int32(8) != 0 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v194 = v160
	v195 = v161
	goto L30
L37:
	;
	v190 = v160
	goto L33
L38:
	;
	goto L39
L39:
	;
	v177 = int32(1)
	if v161 == v177 {
		v190 = v177
		goto L33
	} else {
		goto L40
	}
L40:
	;
	if v168 != int32(84) {
		v190 = v177
		goto L33
	} else {
		goto L41
	}
L41:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v182)), 0, 1))))
	if v184&int32(4) == int32(0) {
		v190 = v177
		goto L33
	} else {
		goto L42
	}
L42:
	;
	goto L36
L43:
	;
	goto L32
L44:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v198 | int32(1)
	goto L46
L45:
	;
	goto L46
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v195
	if v195 == int32(0) {
		goto L26
	} else {
		goto L47
	}
L47:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 1))))
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v209)), 1, 1))))
	if v211&int32(4) != 0 {
		v252 = int32(0)
		goto L25
	} else {
		goto L48
	}
L48:
	;
	goto L26
L49:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	v260 = F_str_to_datetime_or_date_body(m, v253, v254, l2, l3, int32(1), l4, v10+int32(16), v10+int32(12))
	mBase = m.M
	if v260 != 0 {
		v275 = v18
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 23, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 1))) = uint8(v261)
	v263 = int32(0)
	if v261 == v263 {
		v275 = v263
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v266 == int32(2) {
		v275 = v263
		goto L1
	} else {
		goto L52
	}
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v269 | int32(2)
	v275 = int32(1)
	goto L1
}
func F_strdup_root(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	v4 = F_strlen(m, l1)
	mBase = m.M
	v7 = F_alloc_root(m, l0, v4+int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			if v4 == int32(0) {
			} else {
				if v4 == int32(0) {
				} else {
					base.MemoryCopy(m, v7, l1, v4)
				}
			}
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v4)), 0, 1))) = uint8(v17)
		} else {
		}
		return v7
	}
}
func F_string_read(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	v4 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v10 = l2 + int32(256)
	if v7&int32(3) == v4 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	if v157 != 0 {
		goto L35
	} else {
		goto L36
	}
L2:
	;
	v157 = int32(0)
	goto L1
L3:
	;
	v135 = v127
	v136 = v128
	goto L29
L4:
	;
	if v82 == int32(0) {
		goto L2
	} else {
		goto L20
	}
L5:
	;
	v80 = v7
	v81 = v10
	v82 = base.B2i32(v10 != v4)
	goto L4
L6:
	;
	if v10 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
	if v22 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v127 = v7
	v128 = v10
	goto L3
L9:
	;
	goto L10
L10:
	;
	v26 = int32(1)
	v27 = v10 - v26
	v28 = int32(0)
	v29 = base.B2i32(v27 != v28)
	v31 = v7 + v26
	if v31&int32(3) == v28 {
		v80 = v31
		v81 = v27
		v82 = v29
		goto L4
	} else {
		goto L11
	}
L11:
	;
	if v27 == int32(0) {
		v80 = v31
		v81 = v27
		v82 = v29
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v38 == int32(0) {
		v127 = v31
		v128 = v27
		goto L3
	} else {
		goto L13
	}
L13:
	;
	v42 = int32(2)
	v43 = v10 - v42
	v44 = int32(0)
	v45 = base.B2i32(v43 != v44)
	v47 = v7 + v42
	if v47&int32(3) == v44 {
		v80 = v47
		v81 = v43
		v82 = v45
		goto L4
	} else {
		goto L14
	}
L14:
	;
	if v43 == int32(0) {
		v80 = v47
		v81 = v43
		v82 = v45
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	if v54 == int32(0) {
		v127 = v47
		v128 = v43
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v58 = int32(3)
	v59 = v10 - v58
	v60 = int32(0)
	v61 = base.B2i32(v59 != v60)
	v63 = v7 + v58
	if v63&v58 == v60 {
		v80 = v63
		v81 = v59
		v82 = v61
		goto L4
	} else {
		goto L17
	}
L17:
	;
	if v59 == int32(0) {
		v80 = v63
		v81 = v59
		v82 = v61
		goto L4
	} else {
		goto L18
	}
L18:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v70 == int32(0) {
		v127 = v63
		v128 = v59
		goto L3
	} else {
		goto L19
	}
L19:
	;
	v74 = int32(4)
	v77 = v10 - v74
	v80 = v7 + v74
	v81 = v77
	v82 = base.B2i32(v77 != int32(0))
	goto L4
L20:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v85 == int32(0) {
		v119 = v80
		v120 = v81
		goto L21
	} else {
		goto L22
	}
L21:
	;
	if v120 == int32(0) {
		goto L2
	} else {
		goto L28
	}
L22:
	;
	if base.Ui32(v81) < base.Ui32(int32(4)) {
		v119 = v80
		v120 = v81
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v98 = v80
	v99 = v81
	goto L24
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v103 = v102 ^ int32(0)
	v106 = int32(-2139062144)
	if (int32(16843008)-v103|v103)&v106 != v106 {
		v127 = v98
		v128 = v99
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v119 = v111
	v120 = v113
	goto L21
L26:
	;
	v110 = int32(4)
	v111 = v98 + v110
	v113 = v99 - v110
	if base.Ui32(int32(3)) < base.Ui32(v113) {
		v98 = v111
		v99 = v113
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v127 = v119
	v128 = v120
	goto L3
L29:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if int32(0) == v138 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L2
L31:
	;
	v157 = v135
	goto L1
L32:
	;
	goto L33
L33:
	;
	v140 = int32(1)
	v143 = v136 - v140
	if v143 != 0 {
		v135 = v135 + v140
		v136 = v143
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v159 = v157 - v7
	goto L37
L36:
	;
	v159 = v10
	goto L37
L37:
	;
	if base.Ui32(v159) < base.Ui32(l2) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v161 = v159
	goto L40
L39:
	;
	v161 = l2
	goto L40
L40:
	;
	if v161 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	base.MemoryCopy(m, l1, v7, v161)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v163 = v159 + v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v163
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v161 + v7
	return v161
}
func F_strnmov(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	if l2 == int32(0) {
		v21 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v21
L2:
	;
	v7 = l0
	v8 = l1
	v9 = l2
	goto L3
L3:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))) = uint8(v11)
	if v11 == int32(0) {
		v21 = v7
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v21 = v16
	goto L1
L5:
	;
	v15 = int32(1)
	v16 = v7 + v15
	v20 = v9 - v15
	if v20 != 0 {
		v7 = v16
		v8 = v8 + v15
		v9 = v20
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
}
func F_strtol(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(-1)
	v15 = v8 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8))) = base.I64_extend_i32_s(v20 - v21)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v25
	v39 = F___intscan(m, v8+int32(8), l2, int32(1), int64(2147483648))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int32(0)
	} else {
		if l1 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43 + (l0 + (v44 - v45))
		} else {
		}
		m.G0 = v8 + int32(144)
		return base.I32_wrap_i64(v39)
	}
}
func F_strtoull(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(-1)
	v15 = v8 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8))) = base.I64_extend_i32_s(v20 - v21)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v25
	v39 = F___intscan(m, v8+int32(8), l2, int32(1), int64(-1))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int64(0)
	} else {
		if l1 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43 + (l0 + (v44 - v45))
		} else {
		}
		m.G0 = v8 + int32(144)
		return v39
	}
}
func F_struct_end_qb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v3 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v4<<(uint(int32(2))%32))), 0, 4)))
		v10 = v8
	} else {
		v10 = int32(0)
	}
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10*int32(60)+int32(15990032))), 0, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		return v16
	}
}
func F_strxnmov(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
	if l2 == int32(0) {
		v38 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v43 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v43)
	return v38
L2:
	;
	v12 = l0 + l1
	v13 = l0
	v15 = l2
	goto L3
L3:
	;
	if v13 == v12 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v38 = v19
	goto L1
L5:
	;
	v38 = v12
	goto L1
L6:
	;
	goto L7
L7:
	;
	v19 = v13
	v21 = v15
	goto L9
L8:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v33 + int32(4)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v37 != 0 {
		v13 = v19
		v15 = v37
		goto L3
	} else {
		goto L13
	}
L9:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v24)
	if v24 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v38 = v12
	goto L1
L11:
	;
	v28 = int32(1)
	v31 = v19 + v28
	if v31 != v12 {
		v19 = v31
		v21 = v21 + v28
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	goto L4
}
