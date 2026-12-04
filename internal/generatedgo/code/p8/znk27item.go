package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK27Item_func_geometry_from_wkb12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v9 = F_alloc_root(m, v7, int32(128))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v19
			v21 = int32(4)
			base.Simd_p_fx113(m, l0, v9)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16260496)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v36 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v36
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = v35
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 2))) = uint16(v36)
			v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 52, 8))) = v41
			v43 = int32(60)
			base.Simd_p_fx114(m, l0, v9)
			v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 76, 1))) = uint8(v47)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16279172)
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 80, 4))) = v51
			v53 = int32(84)
			base.Simd_p_fx115(m, l0, v9)
			v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = v57
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 1))) = uint8(v59)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16362360)
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16441300)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 120, 8))) = v63
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v67
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v9
		} else {
		}
		return v9
	}
}
func F__ZNK27Item_func_spatial_operation12shallow_copyEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v118, v118__h uint64
	_, _ = v118, v118__h
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	v9 = m.G0
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v12 = F_alloc_root(m, v10, int32(472))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		m.ExcPending = 0
		m.G0 = v9
		F__ZSt9terminatev(m)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v12 != 0 {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v23
			v25 = int32(4)
			base.Simd_p_fx113(m, l0, v12)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16260496)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v31
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v33
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v37
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v40 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = v40
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v39
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 2))) = uint16(v40)
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 8))) = v45
			v47 = int32(60)
			base.Simd_p_fx114(m, l0, v12)
			v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v51)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16279172)
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v55
			v57 = int32(84)
			base.Simd_p_fx115(m, l0, v12)
			v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 8))) = v61
			v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 1))) = uint8(v63)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16362360)
			v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(16458520)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 120, 8))) = v67
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = v71
			v73 = int32(136)
			v74 = v12 + v73
			v76 = l0 + v73
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v77
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v79
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 20, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4))) = v12 + int32(148)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4))) = v81
			v88 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 184, 4))) = v88
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 180, 4))) = v12 + int32(176)
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4))) = v93
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = v95
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 200, 4))) = v97
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4))) = v88
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 204, 4))) = v99
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 212, 2))) = uint16(v88)
			v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 216, 4))) = v105
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 220, 4))) = v107
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 224, 4))) = v109
			v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 232, 4))) = v88
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 228, 4))) = v111
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 236, 2))) = uint16(v88)
			v117 = int32(240)
			base.Simd_p_fx815(m, l0, v12)
			v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 256, 4))) = v121
			v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 260, 4))) = v123
			v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 264, 4))) = v125
			v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 272, 4))) = v88
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 268, 4))) = v127
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 276, 2))) = uint16(v88)
			v133 = int32(280)
			base.MemoryCopy(m, v12+v133, l0+v133, int32(72))
			v143 = int32(352)
			v147 = F__ZN14Gcalc_dyn_listC2ERKS_(m, v12+v143, l0+v143)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 68, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 52, 4))) = v147 + int32(56)
			v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 424, 4))) = v159
			v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 428, 4))) = v161
			v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 432, 4))) = v163
			v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
			v166 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 440, 4))) = v166
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 436, 4))) = v165
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 444, 2))) = uint16(v166)
			v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 448, 4))) = v171
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 452, 4))) = v173
			v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 456, 4))) = v175
			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 464, 4))) = v166
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 460, 4))) = v177
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 468, 2))) = uint16(v166)
			v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v183
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v12
		} else {
		}
		return v12
	}
}
