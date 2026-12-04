package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6ha_seq4openEPKcij(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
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
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v70 int64
	_ = v70
	var v71 int32
	_ = v71
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v77 int64
	_ = v77
	var v78 int64
	_ = v78
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	v11 = m.G0
	v13 = v11 + int32(-64)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 552, 4)))
	if v16 == int32(0) {
		v21 = F___pthread_mutex_lock(m, v15+int32(148))
		mBase = m.M
	} else {
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v23 == int32(0) {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 4)))
		v28 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 60, 4))) = v28
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 56, 4))) = v28
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-48))), 0, 4))) = v11 + int32(-40)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(-44))), 0, 4))) = v11 + int32(-12)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = v28
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v11 + int32(-24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v11 + int32(-4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v11 + int32(-32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v11 + int32(-8)
		v59 = F_sscanf(m, v27, int32(8570535), v13)
		mBase = m.M
		v62 = m.ExcPending
		if v62 != 0 {
			return int32(0)
		} else {
			v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8)))
			v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8)))
			v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8)))
			if base.Ui64(v65) < base.Ui64(v64) {
				if base.Ui64(v63) <= base.Ui64(v64-v65) {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 8))) = v65
					v70 = v65
				} else {
					v70 = v64
				}
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 392, 8))) = int64(0)
				v74 = v64
				v75 = v70
			} else {
				v74 = v65
				v75 = v64
			}
			v77 = v74 - v75
			v78 = base.I64_rem_u_s(v77, v63)
			v80 = v75 + v63 - v78 + v77
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 8))) = v80
			v83 = F__Znwm(m, int32(160))
			mBase = m.M
			v84 = m.ExcPending
			if v84 != 0 {
				return int32(0)
			} else {
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 368, 8)))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 152, 1))) = uint8(base.B2i32(base.Ui64(v65) < base.Ui64(v64)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 144, 8))) = v63
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 136, 8))) = v80
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 128, 8))) = v75
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 8))) = v86
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(16883024)
				v96 = v83 + int32(12)
				v97 = int32(0)
				base.MemoryFill(m, v96, v97, int32(116))
				v103 = F_pthread_mutex_init(m, v83+int32(24), v97)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 68, 4))) = v96 - int32(-64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 60, 4))) = v83 + int32(68)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 44, 4))) = v83 + int32(52)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 52, 4))) = v83 + int32(60)
				v116 = int32(18968632)
				v117 = F___pthread_mutex_lock(m, v116)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))) = v96
				v119 = int32(18999864)
				v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4)))
				v122 = F_list_add(m, v121, v96)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4))) = v122
				v125 = F___pthread_mutex_unlock(m, v116)
				mBase = m.M
				v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = v83
				v131 = v83
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 552, 4)))
				if v139 == int32(0) {
					v144 = F___pthread_mutex_unlock(m, v138+int32(148))
					mBase = m.M
				} else {
				}
				m.G0 = v13 - int32(-64)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v131
				v154 = l0 + int32(1240)
				v155 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 32, 4))) = v155
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4))) = v131 + int32(12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 4))) = v155
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v155
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 4))) = v155
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4))) = v155
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = v155
				return int32(0)
			}
		}
	} else {
		v131 = v23
		v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 552, 4)))
		if v139 == int32(0) {
			v144 = F___pthread_mutex_unlock(m, v138+int32(148))
			mBase = m.M
		} else {
		}
		m.G0 = v13 - int32(-64)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4))) = v131
		v154 = l0 + int32(1240)
		v155 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 32, 4))) = v155
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 12, 4))) = v131 + int32(12)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 20, 4))) = v155
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4))) = v155
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 40, 4))) = v155
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 16, 4))) = v155
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4))) = v155
		return int32(0)
	}
}
func F__ZN6ha_seq8positionEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int64
	_ = v4
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1288, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 8))) = v4
	return
}
