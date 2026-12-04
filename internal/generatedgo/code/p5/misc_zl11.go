package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL11dict_acceptPK15charset_info_stPKcS3_Pm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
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
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	v5 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v5
	v14 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v24 = l1 - v14
	goto L1
L1:
	;
	v31 = v24 + int32(1)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v14+v32)), 0, 1))))
	if v34&int32(8) != 0 {
		v24 = v31
		goto L1
	} else {
		goto L3
	}
L2:
	;
	if v32 == int32(0) {
		v143 = l1
		goto L4
	} else {
		goto L5
	}
L3:
	;
	goto L2
L4:
	;
	return v143
L5:
	;
	v41 = v32
	v45 = v31
	v48 = v5
	v49 = v5
	v50 = v24 + int32(2)
	goto L6
L6:
	;
	v52 = int32(255)
	v53 = v41 & v52
	v55 = v48 & v52
	if v53 == v55 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	if v31 != v45 {
		v143 = l1
		goto L4
	} else {
		goto L38
	}
L8:
	;
	goto L7
L9:
	;
	v121 = int32(1)
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1, 1))))
	if v125 != 0 {
		v41 = v125
		v45 = v45 + v121
		v48 = v117
		v49 = v118
		v50 = v50 + v121
		goto L6
	} else {
		goto L37
	}
L10:
	;
	v57 = int32(0)
	if v49 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if v55 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	v59 = v41
	goto L15
L14:
	;
	v59 = v57
	goto L15
L15:
	;
	v117 = v59
	v118 = v57
	goto L9
L16:
	;
	v117 = v48
	v118 = base.B2i32(v49 == int32(0)) & base.B2i32(v53 == int32(92))
	goto L9
L17:
	;
	goto L18
L18:
	;
	switch v53 - int32(34) {
	case 0, 5:
		v117 = v41
		v118 = v49
		goto L9
	case 1, 2, 3, 4:
		goto L19
	default:
		goto L20
	}
L19:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v69 == int32(0) {
		goto L8
	} else {
		goto L22
	}
L20:
	;
	if v53 != int32(96) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v117 = v41
	v118 = v49
	goto L9
L22:
	;
	v73 = int32(1)
	v77 = v69
	goto L23
L23:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v50-int32(2))), 0, 1))))
	if base.Ui32(v87-int32(97)) < base.Ui32(int32(26)) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v117 = int32(0)
	v118 = v49
	goto L9
L25:
	;
	v96 = v77 & int32(255)
	if base.Ui32(v96-int32(97)) < base.Ui32(int32(26)) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v94 = v87 & int32(95)
	goto L28
L27:
	;
	v94 = v87
	goto L28
L28:
	;
	goto L25
L29:
	;
	if v94 == v103 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v103 = v96 & int32(95)
	goto L32
L31:
	;
	v103 = v96
	goto L32
L32:
	;
	goto L29
L33:
	;
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+l2)), 0, 1))))
	if v108 != 0 {
		v73 = v73 + int32(1)
		v77 = v108
		goto L23
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	goto L24
L36:
	;
	goto L8
L37:
	;
	v143 = l1
	goto L4
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1)
	v140 = F_strlen(m, l2)
	mBase = m.M
	v143 = v140 + v31
	goto L4
}
func F__ZL11do_copy_vecPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
	v13 = v10 - v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 148, 4)))
	v17 = v14 - v16
	if v12 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v22 = v8 + v12
	v23 = v9 + v16
	if base.Ui32(v13) < base.Ui32(v17) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))) = uint8(v13)
	goto L1
L3:
	;
	goto L4
L4:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))) = uint16(v13)
	goto L1
L5:
	;
	return
L6:
	;
	if v13 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	if v17 != 0 {
		goto L21
	} else {
		goto L22
	}
L9:
	;
	base.MemoryCopy(m, v22, v23, v13)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10364, 4)))
	if v29 < int32(2) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v33 = v13
	goto L13
L13:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v23)), 0, 1))))
	if v40 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v46, int32(1265), int32(0))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v44 = v33 + int32(1)
	if base.Ui32(v44) < base.Ui32(v17) {
		v33 = v44
		goto L13
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	goto L5
L19:
	;
	return
L20:
	;
	return
L21:
	;
	base.MemoryCopy(m, v22, v23, v17)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v52 = v13 - v17
	if v52 == int32(0) {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	base.MemoryFill(m, v22+v17, int32(0), v52)
	goto L5
}
func F__ZL11release_thdP5trx_tPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1464, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746660, 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+v9<<(uint(int32(5))%32))), 7552, 4))) = int32(0)
	F__ZN5trx_t4freeEv(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		v17 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(368))), 0, 4))) = l1
		v22 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(372))), 0, 4))) = int32(0)
		F__ZNSt3__25mutex4lockEv(m, int32(27745912))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return
		} else {
			v31 = F__Znwm(m, int32(12))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v57 = int32(1)
				v60 = int32(m.ExcTag)
				v61 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v5
				if v57 != 0 {
					F__ZNSt3__25mutex6unlockEv(m, int32(27745912))
					mBase = m.M
					v66 = m.ExcPending
					if v66 != 0 {
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
					}
				} else {
					{
						m.ExcTag = uint32(v60)
						m.ExcVals[0] = uint64(v61)
						m.ExcPending = 1
					}
				}
				return
			} else {
				v33 = int32(27745900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v6
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745900, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v38
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745900, 0, 4))) = v31
				v43 = int32(27745908)
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745908, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27745908, 0, 4))) = v45 + int32(1)
				F__ZNSt3__25mutex6unlockEv(m, int32(27745912))
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					v57 = int32(0)
					v60 = int32(m.ExcTag)
					v61 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v5
					if v57 != 0 {
						F__ZNSt3__25mutex6unlockEv(m, int32(27745912))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
						} else {
							{
								m.ExcTag = uint32(v60)
								m.ExcVals[0] = uint64(v61)
								m.ExcPending = 1
							}
						}
					} else {
						{
							m.ExcTag = uint32(v60)
							m.ExcVals[0] = uint64(v61)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v53 = m.G1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(372))), 0, 4))) = int32(0)
					return
				}
			}
		}
	}
}
