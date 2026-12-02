package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9ha_myisam10delete_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = F_mi_delete(m, v3, l1)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZN9ha_myisam15index_next_sameEPhPKhj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v10 = F_mi_rnext_same(m, v9, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v10
L3:
	;
	return int32(0)
L4:
	;
	if v10 == int32(134) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L2
}
func F__ZN9ha_myisam7rnd_posEPhS0_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v45 int64
	_ = v45
	var v54 int64
	_ = v54
	var v62 int64
	_ = v62
	var v68 int64
	_ = v68
	var v74 int64
	_ = v74
	var v84 int64
	_ = v84
	var v95 int64
	_ = v95
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v130 int64
	_ = v130
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v143 int64
	_ = v143
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	switch v5 - int32(1) {
	case 0:
		v152 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v153 = v152
		v156 = v153
	case 1:
		v147 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v147 | v148<<(uint(int64(8))%64)
	case 2:
		v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v139 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v138 | v139<<(uint(int64(8))%64) | v143<<(uint(int64(16))%64)
	case 3:
		v125 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
		v130 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
		v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v156 = v125 | v126<<(uint(int64(8))%64) | v130<<(uint(int64(16))%64) | v134<<(uint(int64(24))%64)
	case 4:
		v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(1))), 0, 4)))
		v118 = int32(8)
		v156 = v107<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v112^base.I32_rotr(v112, int32(16)))&int32(-16711936))>>(uint(v118)%32))^base.I32_rotr(v112, v118))
	case 5:
		v74 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v84 = int64(8)
		v95 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
		v156 = v74<<(uint(int64(40))%64)&int64(280375465082880) | v74<<(uint(int64(24))%64)&int64(1095216660480) | (v74<<(uint(v84)%64)&int64(4278190080) | int64(base.Ui64(v74)>>(uint(v84)%64))&int64(16711680) | (v95<<(uint(v84)%64)&int64(65280) | int64(base.Ui64(v95<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	case 6:
		v45 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
		v54 = int64(16)
		v62 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
		v68 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
		v156 = v45<<(uint(int64(48))%64)&int64(71776119061217280) | (v45<<(uint(int64(32))%64)&int64(280375465082880) | v45<<(uint(v54)%64)&int64(1095216660480)) | (v45&int64(4278190080) | v62<<(uint(v54)%64)&int64(16711680) | (v68 | v62&int64(65280)))
	case 7:
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v10 = int64(56)
		v12 = int64(65280)
		v14 = int64(40)
		v17 = int64(16711680)
		v19 = int64(24)
		v21 = int64(4278190080)
		v23 = int64(8)
		v156 = v9<<(uint(v10)%64) | v9&v12<<(uint(v14)%64) | (v9&v17<<(uint(v19)%64) | v9&v21<<(uint(v23)%64)) | (int64(base.Ui64(v9)>>(uint(v23)%64))&v21 | int64(base.Ui64(v9)>>(uint(v19)%64))&v17 | (int64(base.Ui64(v9)>>(uint(v14)%64))&v12 | int64(base.Ui64(v9)>>(uint(v10)%64))))
	default:
		v153 = int64(0)
		v156 = v153
	}
	v157 = F_mi_rrnd(m, v4, l1, v156)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		return int32(0)
	} else {
		return v157
	}
}
func F__ZN9ha_myisam9write_rowEPKh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 128, 4)))
	if v5 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v16 = F_mi_write(m, v15, l1)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			v18 = v16
			return v18
		}
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 36, 4)))
		if l1 != v8 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			v16 = F_mi_write(m, v15, l1)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				v18 = v16
				return v18
			}
		} else {
			v10 = F__ZN7handler21update_auto_incrementEv(m, l0)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 != 0 {
					v18 = v10
					return v18
				} else {
					v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
					v16 = F_mi_write(m, v15, l1)
					mBase = m.M
					v17 = m.ExcPending
					if v17 != 0 {
						return int32(0)
					} else {
						v18 = v16
						return v18
					}
				}
			}
		}
	}
}
