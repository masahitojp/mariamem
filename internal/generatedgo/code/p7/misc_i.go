package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_InitSignatureCtx(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v5, v5__h uint64
	_, _ = v5, v5__h
	v4, v4__h = 0x0, 0x0
	if l0 != 0 {
		v5, v5__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l0, int32(20), v5, v5__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = int32(0)
		base.Simd_p_v128_store(m, l0, int32(36), v4, v4__h)
		base.Simd_p_v128_store(m, l0, int32(4), v4, v4__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = l2
	} else {
	}
	return
}
func F___iswprint_l(m *base.Module, l0 int32) int32 {
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	if base.Ui32(l0) <= base.Ui32(int32(254)) {
		return base.B2i32(base.Ui32(int32(32)) < base.Ui32((l0+int32(1))&int32(127)))
	} else {
		v12 = int32(1)
		if base.Ui32(l0-int32(57344)) < base.Ui32(int32(8185)) {
			v32 = v12
		} else {
			if base.Ui32(l0) < base.Ui32(int32(8232)) {
				v32 = v12
			} else {
				if base.Ui32(l0-int32(8234)) < base.Ui32(int32(47062)) {
					v32 = v12
				} else {
					v23 = int32(65534)
					v32 = base.B2i32(l0&v23 != v23) & base.B2i32(base.Ui32(l0-int32(65532)) < base.Ui32(int32(1048580)))
				}
			}
		}
		return v32
	}
}
func F_init_state_maps(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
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
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v107, v107__h uint64
	_, _ = v107, v107__h
	var v109, v109__h uint64
	_, _ = v109, v109__h
	var v112, v112__h uint64
	_, _ = v112, v112__h
	var v113, v113__h uint64
	_, _ = v113, v113__h
	var v116 int32
	_ = v116
	var v117, v117__h uint64
	_, _ = v117, v117__h
	var v121, v121__h uint64
	_, _ = v121, v121__h
	var v124 int32
	_ = v124
	var v125, v125__h uint64
	_, _ = v125, v125__h
	var v129, v129__h uint64
	_, _ = v129, v129__h
	var v133, v133__h uint64
	_, _ = v133, v133__h
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v141, v141__h uint64
	_, _ = v141, v141__h
	var v145, v145__h uint64
	_, _ = v145, v145__h
	var v149, v149__h uint64
	_, _ = v149, v149__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v157, v157__h uint64
	_, _ = v157, v157__h
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v169, v169__h uint64
	_, _ = v169, v169__h
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v177, v177__h uint64
	_, _ = v177, v177__h
	var v181, v181__h uint64
	_, _ = v181, v181__h
	var v185, v185__h uint64
	_, _ = v185, v185__h
	var v189, v189__h uint64
	_, _ = v189, v189__h
	var v193, v193__h uint64
	_, _ = v193, v193__h
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v201, v201__h uint64
	_, _ = v201, v201__h
	var v205, v205__h uint64
	_, _ = v205, v205__h
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v213, v213__h uint64
	_, _ = v213, v213__h
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v221, v221__h uint64
	_, _ = v221, v221__h
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v229, v229__h uint64
	_, _ = v229, v229__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v260 int32
	_ = v260
	v11 = m.G0
	v12 = int32(16)
	v13 = v11 - v12
	m.G0 = v13
	v17 = F_my_once_alloc(m, int32(512), v12)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v17
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v17 + int32(256)
	v33 = int32(0)
	goto L6
L4:
	;
	v260 = int32(1)
	goto L5
L5:
	;
	m.G0 = v13 + int32(16)
	return v260
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v33+int32(1))), 0, 1))))
	if v41&int32(3) != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v83 = int32(18)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))) = uint8(v83)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 44, 4))) = int32(336601636)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 33, 4))) = int32(34283784)
	v89 = int32(21)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 42, 1))) = uint8(v89)
	v91 = int32(2577)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 38, 2))) = uint16(v91)
	v93 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 62, 1))) = uint8(v93)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 58, 4))) = int32(134813207)
	v97 = int32(6179)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 63, 2))) = uint16(v97)
	v99 = int32(17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 124, 1))) = uint8(v99)
	v101 = int32(6914)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 95, 2))) = uint16(v101)
	v103 = int32(19)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))) = uint8(v103)
	v107, v107__h = 0x202020202020202, 0x202020202020202
	v109, v109__h = 0xe0e0e0e0e0e0e0e, 0xe0e0e0e0e0e0e0e
	v112, v112__h = 0x101010101010101, 0x101010101010101
	v116 = int32(0)
	v124 = int32(32)
	base.Simd_p_fx859(m, v17, v107, v107__h, v109, v109__h, v112, v112__h)
	v236 = int32(30)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 1))) = uint8(v236)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 1))) = uint8(v236)
	v240 = int32(31)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 98, 1))) = uint8(v240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 66, 1))) = uint8(v240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 110, 1))) = uint8(v124)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 78, 1))) = uint8(v124)
	v260 = v116
	goto L5
L8:
	;
	v80 = v33 + int32(1)
	if v80 != int32(256) {
		v33 = v80
		goto L6
	} else {
		goto L22
	}
L9:
	;
	v45 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v33)), 0, 1))) = uint8(v45)
	goto L8
L10:
	;
	goto L11
L11:
	;
	if v41&int32(4) != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v50 = int32(14)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v33)), 0, 1))) = uint8(v50)
	goto L8
L13:
	;
	goto L14
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v33)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 88, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32) int32)(m, l0, v13+int32(15), v13+int32(16))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(-6)) <= base.Ui32(v57+int32(100)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v33)), 0, 1))) = uint8(v64)
	goto L8
L17:
	;
	goto L18
L18:
	;
	v66 = v17 + v33
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v33+int32(1))), 0, 1))))
	if v71&int32(8) != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v74 = int32(26)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v74)
	goto L8
L20:
	;
	goto L21
L21:
	;
	v76 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v76)
	goto L8
L22:
	;
	goto L7
}
