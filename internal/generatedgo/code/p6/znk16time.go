package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Time_zone_offset24get_timezone_informationEP5my_tzPK13st_mysql_time(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	goto L5
L3:
	;
	return
L4:
	;
	goto L3
L5:
	;
	v15 = l1 + int32(4)
	v16 = v12
	v17 = int32(63)
	goto L8
L7:
	;
	v33 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v33)
	goto L4
L8:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))) = uint8(v19)
	if v19 == int32(0) {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v23 = int32(1)
	v24 = v15 + v23
	v28 = v17 - v23
	if v28 != 0 {
		v15 = v24
		v16 = v16 + v23
		v17 = v28
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
}
func F__ZNK16Time_zone_system15TIME_to_gmt_secEPK13st_mysql_timePj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v10 = F_my_system_gmt_sec(m, l1, v6+int32(12), l2)
	m.G0 = v6 + v5
	return v10
}
func F__ZNK16Time_zone_system24get_timezone_informationEP5my_tzPK13st_mysql_time(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v36 int32
	_ = v36
	var v40 int64
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, v8+int32(12))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v17 = m.G0
		v19 = v17 + int32(-64)
		m.G0 = v19
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8))) = base.I64_extend_i32_s(v14)
		v25 = v17 + int32(-56)
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(-8))), 0, 8)))
		if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v27-int64(67908586878892801)) {
			v36 = int32(0)
			F___secs_to_zone(m, v17+int32(-24), v17+int32(-20), v36, v17+int32(-16))
			mBase = m.M
			v40 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4))))
			v42 = F___secs_to_tm(m, v27+v40, v25)
			mBase = m.M
			if v36 <= v42 {
			} else {
				v45 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(61)
			}
		} else {
			v45 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = int32(61)
		}
		v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v48
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v50
		v56 = F_snprintf(m, l1+int32(4), int32(64), int32(8519065), v19)
		mBase = m.M
		v57 = m.ExcPending
		if v57 != 0 {
			return
		} else {
			m.G0 = v19 - int32(-64)
			m.G0 = v8 + int32(16)
			return
		}
	}
}
func F__ZNK16Time_zone_system8get_nameEv(m *base.Module, l0 int32) int32 {
	return int32(27498868)
}
