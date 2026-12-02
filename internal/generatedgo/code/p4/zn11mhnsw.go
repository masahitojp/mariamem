package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11MHNSW_ShareC2EP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v8 int32
	_ = v8
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v180 int32
	_ = v180
	var v185 int64
	_ = v185
	var v189 int64
	_ = v189
	var v193 int64
	_ = v193
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	v3 = int32(0)
	v5, v5__h = 0x0, 0x0
	v8 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 8))) = int64(4603579539098121011)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16853392)
	base.Simd_p_v128_store(m, l0, int32(304), v5, v5__h)
	base.Simd_p_v128_store(m, l0, int32(320), v5, v5__h)
	base.Simd_p_v128_store(m, l0, int32(336), v5, v5__h)
	v24 = l0 + int32(352)
	v33 = F_my_hash_init2(m, v3, v24, v3, int32(18519724), int32(8), v3, v3, int32(12209), v3, int32(1))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		return int32(0)
	} else {
		v37 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 468, 4))) = v37
		v39 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 8))) = v39
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8))) = v39
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 396, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = v44
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 156, 4)))
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 396, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4))) = v48
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 260, 4)))
		v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 644, 4)))
		v53 = int32(120)
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+v52*v53)), 112, 4)))
		v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 480, 4))) = uint32(v57)
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 260, 4)))
		v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 644, 4)))
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+v61*v53)), 112, 4)))
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4))) = v37
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4))) = v66
		v76 = m.G0
		v78 = v76 - int32(32)
		v80 = v78 + int32(8)
		v81 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 8))) = v81
		v84 = v78 + int32(16)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8))) = v81
		v88 = v78 + int32(24)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v81
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v81
		v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(424))), 0, 8))) = v93
		v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(432))), 0, 8))) = v97
		v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(440))), 0, 8))) = v101
		v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(448))), 0, 8))) = v105
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = int32(0)
		v116 = m.G0
		v118 = v116 - int32(32)
		v120 = v118 + int32(16)
		v121 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8))) = v121
		v124 = v118 + int32(24)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v121
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8))) = v121
		v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 8))) = v129
		v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(12))), 0, 8))) = v133
		v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(20))), 0, 8))) = v137
		v146 = int32(0)
		for {
			if base.Ui32(int32(8)) <= base.Ui32(v146) {
				break
			} else {
				v165 = l0 + int32(32) + v146*int32(28)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 24, 4))) = int32(0)
				v172 = m.G0
				v174 = v172 - int32(32)
				v175 = int32(16)
				v176 = v174 + v175
				v177 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8))) = v177
				v180 = v174 + int32(24)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8))) = v177
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 8))) = v177
				v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8))) = v185
				v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+int32(8))), 0, 8))) = v189
				v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v175)), 0, 8))) = v193
				v146 = v146 + int32(1)
				continue
			}
			break
		}
		v154 = int32(0)
		F_init_alloc_root(m, v154, l0+int32(260), int32(1048576), v154, v154)
		mBase = m.M
		v161 = m.ExcPending
		if v161 != 0 {
			v200 = int32(m.ExcTag)
			v201 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			F_my_hash_free(m, v24)
			mBase = m.M
			v205 = m.ExcPending
			if v205 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v211 = m.ExcPending
				if v211 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v200)
					m.ExcVals[0] = uint64(v201)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			return l0
		}
	}
}
