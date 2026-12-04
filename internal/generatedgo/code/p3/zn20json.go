package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20Json_schema_contains8validateEPK16st_json_engine_tP11st_mem_rootPKhS6_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 float64
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v96 float64
	_ = v96
	var v115 int32
	_ = v115
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(112)
	m.G0 = v11
	base.MemoryCopy(m, v11+int32(8), l1, int32(104))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v17 != int32(2) {
		v115 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(112)
	return v115
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v23 = F_json_scan_next(m, v11+int32(8))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v115 = int32(1)
	goto L1
L4:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v95 != 0 {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 8)))
	if base.F64_ge(v82, base.F64_convert_i32_u(v75)) == int32(0) {
		goto L3
	} else {
		goto L29
	}
L6:
	;
	v70 = int32(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v71 == v70 {
		goto L3
	} else {
		goto L28
	}
L7:
	;
	return int32(0)
L8:
	;
	if v23 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	if v27 < v20 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v33 = int32(0)
	goto L11
L11:
	;
	v42 = F_json_read_value(m, v11+int32(8))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L13
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v69 != 0 {
		v75 = v60
		v78 = v69
		goto L5
	} else {
		goto L26
	}
L13:
	;
	if v42 != 0 {
		goto L3
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(8), l2, l0+int32(32))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
	if v50 <= int32(2) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	v56 = F_json_skip_to_level(m, v11+int32(8), v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v60 = v33 + (v48 ^ int32(1))
	v63 = F_json_scan_next(m, v11+int32(8))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L7
	} else {
		goto L21
	}
L19:
	;
	if v56 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	if v63 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 104, 4)))
	if v20 <= v67 {
		v33 = v60
		goto L11
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L12
L25:
	;
	goto L24
L26:
	;
	if v60 != 0 {
		v88 = v60
		goto L4
	} else {
		goto L27
	}
L27:
	;
	goto L3
L28:
	;
	v75 = v70
	v78 = v71
	goto L5
L29:
	;
	v88 = v75
	goto L4
L30:
	;
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 8)))
	if base.F64_le(v96, base.F64_convert_i32_u(v88)) == int32(0) {
		goto L3
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v88 != 0 {
		v115 = v6
		goto L1
	} else {
		goto L34
	}
L33:
	;
	v115 = v6
	goto L1
L34:
	;
	goto L3
}
func F__ZN20Json_schema_max_prop14handle_keywordEP3THDP11st_mem_rootP16st_json_engine_tPKcS7_P4ListI19Json_schema_keywordE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 float64
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v15 != int32(4) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8493658)
		F_my_error(m, int32(4193), int32(0), v11+int32(16))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			v55 = int32(1)
			m.G0 = v11 + int32(32)
			return v55
		}
	} else {
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 4)))
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 104, 4)))
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 72, 4)))
		v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32) float64)(m, v29, v30, v31, v11+int32(24), v11+int32(28))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if base.F64_lt(v38, float64(0)) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = int32(8493658)
				F_my_error(m, int32(4193), int32(0), v11)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v55 = int32(1)
					m.G0 = v11 + int32(32)
					return v55
				}
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(v38))
				v55 = int32(0)
				m.G0 = v11 + int32(32)
				return v55
			}
		}
	}
}
