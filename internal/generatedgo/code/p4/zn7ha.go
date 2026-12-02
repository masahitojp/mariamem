package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7ha_tina15delete_all_rowsEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13668, 1))))
	if v3 == int32(0) {
		v6 = m.G1
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(368))), 0, 4)))
		v10 = int32(131)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v10
		return v10
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 681, 1))))
		if v15 != 0 {
			v23 = v14
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 688, 4)))
			v28 = F_my_chsize(m, v24, int64(0), int32(0), int32(16))
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
				v33 = int32(536)
				v35 = F___pthread_mutex_lock(m, v32+v33)
				mBase = m.M
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 696, 8))) = v30
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
				v42 = F___pthread_mutex_unlock(m, v39+v33)
				mBase = m.M
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = v30
				v47 = base.B2i32(int32(0) < v28)
				return v47
			}
		} else {
			v17 = F__ZN7ha_tina16init_tina_writerEv(m, l0)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				if v17 != 0 {
					v47 = int32(-1)
					return v47
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
					v23 = v21
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 688, 4)))
					v28 = F_my_chsize(m, v24, int64(0), int32(0), int32(16))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						v30 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v30
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						v33 = int32(536)
						v35 = F___pthread_mutex_lock(m, v32+v33)
						mBase = m.M
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 696, 8))) = v30
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
						v42 = F___pthread_mutex_unlock(m, v39+v33)
						mBase = m.M
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 8))) = v30
						v47 = base.B2i32(int32(0) < v28)
						return v47
					}
				}
			}
		}
	}
}
func F__ZN7ha_tina7rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v22 int64
	_ = v22
	var v44 int64
	_ = v44
	var v53 int64
	_ = v53
	var v61 int64
	_ = v61
	var v67 int64
	_ = v67
	var v73 int64
	_ = v73
	var v83 int64
	_ = v83
	var v94 int64
	_ = v94
	var v106 int64
	_ = v106
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v129 int64
	_ = v129
	var v133 int64
	_ = v133
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v146 int64
	_ = v146
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	switch v4 - int32(1) {
	case 0:
		v151 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v152 = v151
		v155 = v152
	case 1:
		v146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v147 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v155 = v146 | v147<<(uint(int64(8))%64)
	case 2:
		v137 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v142 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v155 = v137 | v138<<(uint(int64(8))%64) | v142<<(uint(int64(16))%64)
	case 3:
		v124 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v125 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v129 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v155 = v124 | v125<<(uint(int64(8))%64) | v129<<(uint(int64(16))%64) | v133<<(uint(int64(24))%64)
	case 4:
		v106 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
		v117 = int32(8)
		v155 = v106<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v111^base.I32_rotr(v111, int32(16)))&int32(-16711936))>>(uint(v117)%32))^base.I32_rotr(v111, v117))
	case 5:
		v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v83 = int64(8)
		v94 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
		v155 = v73<<(uint(int64(40))%64)&int64(280375465082880) | v73<<(uint(int64(24))%64)&int64(1095216660480) | (v73<<(uint(v83)%64)&int64(4278190080) | int64(base.Ui64(v73)>>(uint(v83)%64))&int64(16711680) | (v94<<(uint(v83)%64)&int64(65280) | int64(base.Ui64(v94<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v53 = int64(16)
		v61 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v67 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v155 = v44<<(uint(int64(48))%64)&int64(71776119061217280) | (v44<<(uint(int64(32))%64)&int64(280375465082880) | v44<<(uint(v53)%64)&int64(1095216660480)) | (v44&int64(4278190080) | v61<<(uint(v53)%64)&int64(16711680) | (v67 | v61&int64(65280)))
	case 7:
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v9 = int64(56)
		v11 = int64(65280)
		v13 = int64(40)
		v16 = int64(16711680)
		v18 = int64(24)
		v20 = int64(4278190080)
		v22 = int64(8)
		v155 = v8<<(uint(v9)%64) | v8&v11<<(uint(v13)%64) | (v8&v16<<(uint(v18)%64) | v8&v20<<(uint(v22)%64)) | (int64(base.Ui64(v8)>>(uint(v22)%64))&v20 | int64(base.Ui64(v8)>>(uint(v18)%64))&v16 | (int64(base.Ui64(v8)>>(uint(v13)%64))&v11 | int64(base.Ui64(v8)>>(uint(v9)%64))))
	default:
		v152 = int64(0)
		v155 = v152
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8))) = v155
	v157 = F__ZN7ha_tina16find_current_rowEPh(m, l0, l1)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		return int32(0)
	} else {
		return v157
	}
}
