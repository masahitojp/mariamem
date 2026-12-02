package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_trnman_get_min_safe_trid(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int64
	_ = v6
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	v3 = int32(18999032)
	v4 = F___pthread_mutex_lock(m, v3)
	mBase = m.M
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 8)))
	v11 = F___pthread_mutex_unlock(m, v3)
	mBase = m.M
	if base.Ui64(v9) < base.Ui64(v6) {
		v13 = v9
	} else {
		v13 = v6
	}
	return v13
}
func F_trnman_init(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v108 int32
	_ = v108
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	v6 = F_my_malloc(m, int32(262140), int32(48))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4))) = v6
		if v6 == int32(0) {
			return int32(1)
		} else {
			v16 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998496, 0, 8))) = v16
			v19 = int64(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998616, 0, 8))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998608, 0, 8))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998600, 0, 4))) = int32(18998440)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998484, 0, 4))) = int32(18998552)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998736, 0, 8))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998712, 0, 4))) = int32(18998776)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998820, 0, 4))) = int32(18998664)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394120, 0, 8))) = int64(-9223372036854775807 - 1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27394088, 0, 8))) = v19
			v46 = int32(4)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998436, 0, 4))) = v6 - v46
			v50 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998488, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998596, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998824, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998708, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998888, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998892, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998896, 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998900, 0, 4))) = v50
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542968, 0, 8))) = l0
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998904, 0, 8))) = l0
			v77 = int32(18998912)
			v87 = int32(18998932)
			F_lf_dynarray_init(m, v87, int32(96))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 32, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 36, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 40, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 28, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 20, 4))) = int32(1175)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 52, 8))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 44, 4))) = int32(20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 48, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998932, 24, 4))) = v87
			F_lf_dynarray_init(m, v77, v46)
			mBase = m.M
			v108 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 112, 4))) = v108
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 108, 4))) = v108
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 104, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 100, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 96, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 92, 4))) = int32(18519724)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 88, 4))) = int32(1176)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 84, 4))) = int32(1177)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 80, 4))) = int32(1185)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998912, 116, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999056, 0, 4))) = int32(0)
			v134 = m.G0
			v136 = v134 - int32(32)
			v138 = v136 + int32(16)
			v139 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8))) = v139
			v142 = v136 + int32(24)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8))) = v139
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 8))) = v139
			v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999032, 0, 8))) = v147
			v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999040, 0, 8))) = v151
			v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999048, 0, 8))) = v155
			return int32(0)
		}
	}
}
