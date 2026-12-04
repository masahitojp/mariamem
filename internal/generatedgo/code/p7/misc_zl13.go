package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL13recursive_RDPRKNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEEEdRS4_jj(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 float64
	_ = v44
	var v47 int32
	_ = v47
	var v48 float64
	_ = v48
	var v49 float64
	_ = v49
	var v51 int32
	_ = v51
	var v53 float64
	_ = v53
	var v56 float64
	_ = v56
	var v57 float64
	_ = v57
	var v59 float64
	_ = v59
	var v73 int32
	_ = v73
	var v74 float64
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v84 float64
	_ = v84
	var v85 float64
	_ = v85
	var v89 float64
	_ = v89
	var v90 float64
	_ = v90
	var v92 float64
	_ = v92
	var v94 float64
	_ = v94
	var v97 float64
	_ = v97
	var v100 float64
	_ = v100
	var v101 int32
	_ = v101
	var v102 float64
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v121 int32
	_ = v121
	var v122 float64
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v134 float64
	_ = v134
	var v135 float64
	_ = v135
	var v137 float64
	_ = v137
	var v138 float64
	_ = v138
	var v140 float64
	_ = v140
	var v142 float64
	_ = v142
	var v145 float64
	_ = v145
	var v148 float64
	_ = v148
	var v149 int32
	_ = v149
	var v150 float64
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v163 int32
	_ = v163
	var v164 float64
	_ = v164
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	if base.Ui32(l4) <= base.Ui32(l3) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v22 = l3
	v25 = l3
	goto L3
L3:
	;
	v38 = v22 + int32(1)
	if base.Ui32(l4) <= base.Ui32(v38) {
		v163 = v25
		v164 = float64(0)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v22 == int32(0) {
		goto L1
	} else {
		goto L34
	}
L5:
	;
	if base.F64_lt(l1, v164) != 0 {
		goto L28
	} else {
		goto L29
	}
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v41 = int32(4)
	v43 = v40 + l4<<(uint(v41)%32)
	v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
	v47 = v40 + v22<<(uint(v41)%32)
	v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v49 = base.F64_sub(v44, v48)
	v51 = int32(8)
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v51)), 0, 8)))
	v56 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v51)), 0, 8)))
	v57 = base.F64_sub(v53, v56)
	v59 = base.F64_add(base.F64_mul(v49, v49), base.F64_mul(v57, v57))
	if base.F64_gt(v59, float64(0)) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v73 = v22
	v74 = float64(0)
	v75 = v47 + int32(16)
	v78 = v38
	goto L10
L8:
	;
	goto L9
L9:
	;
	v109 = base.F64_sqrt(v59)
	v110 = base.F64_div(v57, v109)
	v111 = base.F64_div(v49, v109)
	v121 = v22
	v122 = float64(0)
	v123 = v47 + int32(24)
	v126 = v38
	goto L19
L10:
	;
	v84 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v85 = base.F64_sub(v84, v48)
	v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+int32(8))), 0, 8)))
	v90 = base.F64_sub(v89, v56)
	v92 = base.F64_add(base.F64_mul(v49, v85), base.F64_mul(v90, v57))
	v94 = base.F64_sub(v85, base.F64_mul(v92, v49))
	v97 = base.F64_sub(v90, base.F64_mul(v92, v57))
	v100 = base.F64_sqrt(base.F64_add(base.F64_mul(v94, v94), base.F64_mul(v97, v97)))
	v101 = base.F64_gt(v100, v74)
	if v101 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v163 = v103
	v164 = v102
	goto L5
L12:
	;
	v102 = v100
	goto L14
L13:
	;
	v102 = v74
	goto L14
L14:
	;
	if v101 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v103 = v78
	goto L17
L16:
	;
	v103 = v73
	goto L17
L17:
	;
	v107 = v78 + int32(1)
	if l4 != v107 {
		v73 = v103
		v74 = v102
		v75 = v75 + int32(16)
		v78 = v107
		goto L10
	} else {
		goto L18
	}
L18:
	;
	goto L11
L19:
	;
	v134 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123-int32(8))), 0, 8)))
	v135 = base.F64_sub(v134, v48)
	v137 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8)))
	v138 = base.F64_sub(v137, v56)
	v140 = base.F64_add(base.F64_mul(v111, v135), base.F64_mul(v138, v110))
	v142 = base.F64_sub(v135, base.F64_mul(v140, v111))
	v145 = base.F64_sub(v138, base.F64_mul(v140, v110))
	v148 = base.F64_sqrt(base.F64_add(base.F64_mul(v142, v142), base.F64_mul(v145, v145)))
	v149 = base.F64_gt(v148, v122)
	if v149 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v163 = v151
	v164 = v150
	goto L5
L21:
	;
	v150 = v148
	goto L23
L22:
	;
	v150 = v122
	goto L23
L23:
	;
	if v149 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v151 = v126
	goto L26
L25:
	;
	v151 = v121
	goto L26
L26:
	;
	v155 = v126 + int32(1)
	if l4 != v155 {
		v121 = v151
		v122 = v150
		v123 = v123 + int32(16)
		v126 = v155
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	F__ZL13recursive_RDPRKNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEEEdRS4_jj(m, l0, l1, l2, v22, v163)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	goto L4
L31:
	;
	return
L32:
	;
	if base.Ui32(v163) < base.Ui32(l4) {
		v22 = v163
		v25 = v163
		goto L3
	} else {
		goto L33
	}
L33:
	;
	goto L1
L34:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m, l2, v180+v22<<(uint(int32(4))%32))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L1
}
func F__ZL13rr_index_lastP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(9891)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 36, 4)))
	v8 = F__ZN7handler13ha_index_lastEPh(m, v6, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(0) {
			return int32(0)
		} else {
			v16 = F__ZL15rr_handle_errorP11READ_RECORDi(m, l0, v8)
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				return v16
			}
		}
	}
}
func F__ZL13send_header_2P8Protocolb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
	v13 = v6 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	F__ZL20fill_header_2_fieldsP3THDP4ListI4ItemEb(m, v15, v13, l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
		v27 = m.T0[v26].(func(*base.Module, int32, int32, int32) int32)(m, l0, v6+int32(4), int32(3))
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(16)
			return v27
		}
	}
}
func F__ZL13update_localeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	if l2 == int32(1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2512, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4))) = v8
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403568, 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403572, 0, 4))) = v16
		return int32(0)
	}
}
